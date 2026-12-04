// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package cmd

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/elboletaire/manga-downloader/bac"
	"github.com/elboletaire/manga-downloader/browser"
	"github.com/elboletaire/manga-downloader/downloader"
	"github.com/elboletaire/manga-downloader/grabber"
	mangahttp "github.com/elboletaire/manga-downloader/http"
	"github.com/elboletaire/manga-downloader/packer"
	"github.com/elboletaire/manga-downloader/ranges"
	"github.com/fatih/color"
	"github.com/manifoldco/promptui"
	"github.com/spf13/cobra"
	"github.com/vbauerster/mpb/v8"
	"github.com/vbauerster/mpb/v8/decor"
	"golang.org/x/term"

	cc "github.com/ivanpirog/coloredcobra"
)

var settings grabber.Settings

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "manga-downloader [flags] [url] [ranges]",
	Short: "Helps you download mangas from websites to CBZ files",

	// A config or runtime failure is not a usage mistake: print it once (in
	// Execute) instead of dumping the whole help text and repeating it.
	SilenceUsage:  true,
	SilenceErrors: true,

	Long: `With manga-downloader you can easily convert/download web based mangas to CBZ files.

You only need to specify the URL of the manga and the chapters you want to download as a range.

Note the URL must be of the index of the manga, not a single chapter.`,
	Example: colorizeHelp(`  manga-downloader https://inmanga.com/ver/manga/Fire-Punch/17748683-8986-4628-934a-e94a47fe5d59

Would ask you if you want to download all chapters of Fire Punch (1-83).

  manga-downloader https://inmanga.com/ver/manga/Dr-Stone/d9e47ba6-7dfc-401d-a21c-19326c2ea45f 1-10

Would download chapters 1 to 10 of Dr. Stone from inmanga.com.

  manga-downloader https://inmanga.com/ver/manga/Dr-Stone/d9e47ba6-7dfc-401d-a21c-19326c2ea45f 1-10,12,15-20

Would download chapters 1 to 10, 12 and 15 to 20 of Dr. Stone from inmanga.com.

  manga-downloader --language es https://mangadex.org/title/e7eabe96-aa17-476f-b431-2497d5e9d060/black-clover 10-20

Would download chapters 10 to 20 of Black Clover from mangadex.org in Spanish.

  manga-downloader --language es --bundle https://mangadex.org/title/e7eabe96-aa17-476f-b431-2497d5e9d060/black-clover 10-20

It would also download chapters 10 to 20 of Black Clover from mangadex.org in Spanish, but in this case would bundle them into a single file.

Note arguments aren't really positional, you can specify them in any order:

  manga-downloader --language es 10-20 https://mangadex.org/title/e7eabe96-aa17-476f-b431-2497d5e9d060/black-clover --bundle`),
	Args: func(cmd *cobra.Command, args []string) error {
		if v, _ := cmd.Flags().GetBool("version"); v {
			return nil
		}
		return cobra.MinimumNArgs(1)(cmd, args)
	},
	Run: Run,
}

// ensureOutputDir creates the configured output directory (including parents)
// so the packers can create the per-chapter path inside it. An empty value
// keeps the historical behaviour of writing to the current directory.
func ensureOutputDir(dir string) error {
	if dir == "" {
		return nil
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	return nil
}

// Exit codes of the root command. They are the contract scripts and CI rely on:
// a failed download must never be reported as success (P13-M1 A3).
const (
	exitOK        = 0   // every requested chapter downloaded, packed and present
	exitPartial   = 3   // some chapters failed, the rest is usable
	exitFailure   = 1   // nothing usable was produced
	exitInterrupt = 130 // user cancelled (SIGINT/SIGTERM)
)

// newSite and newSignalContext are indirections so tests can drive runRoot
// without real network access or a real terminal signal.
var (
	newSite          = grabber.NewSite
	newSignalContext = defaultSignalContext
)

// defaultSignalContext returns a context cancelled by the first SIGINT/SIGTERM
// and a stop function. A second signal exits immediately: after the first
// Ctrl+C a phase that cannot be interrupted (a hung Chrome, a blocked syscall)
// would otherwise leave the process unkillable short of SIGKILL (P14 P1-4).
func defaultSignalContext() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())
	sigCh := make(chan os.Signal, 2)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	// done is the goroutine's exit signal. It must not be ctx.Done(): the first
	// interrupt cancels ctx, and selecting on ctx.Done() afterwards would race
	// the second-signal case and usually win, making the hard exit unreachable.
	done := make(chan struct{})
	var stopOnce sync.Once
	stop := func() {
		stopOnce.Do(func() {
			signal.Stop(sigCh)
			close(done)
			cancel()
		})
	}

	go func() {
		select {
		case <-sigCh:
			cancel()
		case <-done:
			return
		}
		select {
		case <-sigCh:
			// Second interrupt: the graceful path had its chance.
			fmt.Fprintln(os.Stderr, "\ninterrupted twice, exiting immediately")
			browser.Close()
			os.Exit(exitInterrupt)
		case <-done:
		}
	}()

	return ctx, stop
}

// overallTimeout bounds a whole run (0 = no limit). It is the answer to "the
// download hung for six hours": per-request timeouts bound each exchange, this
// bounds the sum.
var overallTimeout time.Duration

// progressOutput is where the progress bars draw; tests point it at io.Discard so
// runRoot stays quiet and fast when it is exercised in-process.
var progressOutput io.Writer = color.Output

// progressMu serialises writes to progressOutput. Chapter workers run in their
// own goroutines and each prints a "saved file" line when it finishes, so an
// unlocked Fprintf interleaves partial lines (and is a data race on any writer
// that is not an *os.File, such as the bytes.Buffer a test captures into).
var progressMu sync.Mutex

// printProgress writes one complete line to progressOutput.
func printProgress(format string, args ...any) {
	progressMu.Lock()
	defer progressMu.Unlock()
	fmt.Fprintf(progressOutput, format, args...)
}

// lockedWriter routes a writer's bytes through progressMu. The progress bar
// repaints from its own goroutine while chapter workers print "saved file"
// lines, and both end up on the same terminal: without this the bar can cut a
// log line in half (P25 audit S4 #19). The bar library has its own internal
// lock, but it does not know about progressOutput.
type lockedWriter struct{ w io.Writer }

func (l lockedWriter) Write(p []byte) (int, error) {
	progressMu.Lock()
	defer progressMu.Unlock()
	return l.w.Write(p)
}

// errorOutput is where diagnostics go. It is deliberately separate from stdout
// so a caller can pipe the result stream and still see warnings and failures
// (P14 audit R-06: everything used to land on stdout).
var errorOutput io.Writer = color.Error

// errorf prints a failure diagnostic on stderr and keeps stdout for results.
func errorf(format string, args ...interface{}) {
	color.New(color.FgRed).Fprintf(errorOutput, format+"\n", args...)
}

// warnf prints a warning on stderr: warnings are diagnostics, not results.
func warnf(format string, args ...interface{}) {
	color.New(color.FgYellow).Fprintf(errorOutput, format+"\n", args...)
}

// allowPartial keeps the partial result (exit code 3) usable from scripts: the
// run still marks the output as incomplete, but exits 0.
var allowPartial bool

// resumeDownloads makes a re-run skip chapters whose archive is already on disk
// and passes verification, instead of downloading and re-packing every chapter.
var resumeDownloads bool

// assumeYes skips the "download all chapters?" confirmation. It never defaults
// to true: a script that pipes "n" must keep getting exit 130 (see the
// interrupted/cancelled contract), and downloading a whole series must stay an
// explicit choice.
var assumeYes bool

// Run is the main function of the root command, the main downloading cmd. It
// only maps the outcome of runRoot to the process exit code.
func Run(cmd *cobra.Command, args []string) {
	exit(runRoot(cmd, args))
}

// runRoot performs the download and returns the exit code. It never calls
// os.Exit, so tests can assert the exact code of every outcome (success,
// partial, failure, interrupt) instead of inferring it from log text.
func runRoot(cmd *cobra.Command, args []string) int {
	// `--version` is what the bug-report template asks for; honor it as an
	// alias of the `version` command so both produce identical output
	if v, _ := cmd.Flags().GetBool("version"); v {
		showVersion()
		return exitOK
	}

	// ensure the shared Chrome process (if any) is killed on exit
	defer browser.Close()
	browser.SetVisible(settings.BrowserVisible)
	// --browser-visible-timeout 0 means "headless only": a challenge fails
	// immediately instead of opening a window an unattended run can't solve
	browser.SetVisibleTimeout(settings.BrowserVisibleTimeout)

	// route every plain-HTTP request (and the shared browser) through a proxy
	// before anything is fetched; some sites/CDNs are only reachable through one
	if err := applyProxy(); err != nil {
		errorf("Error: %s", err)
		return exitFailure
	}

	if settings.Format != packer.FormatCBZ && settings.Format != packer.FormatRaw {
		errorf("Error: invalid format %q, must be %q or %q", settings.Format, packer.FormatCBZ, packer.FormatRaw)
		return exitFailure
	}

	// validated here (and only here) so Grabber.GetConvertImages can ignore the
	// parse error later, the same way maxUint8Flag ignores its own
	if _, err := grabber.ParseConvertFormats(settings.ConvertImages); err != nil {
		errorf("Error: invalid --convert-images value: %s", err)
		return exitFailure
	}

	// The packers write into OutputDir but create only the chapter path below
	// it; without this a nested --output-dir failed every save with ENOENT.
	if err := ensureOutputDir(settings.OutputDir); err != nil {
		errorf("Error: cannot create output directory %q: %s", settings.OutputDir, err)
		return exitFailure
	}

	// A27: Ctrl+C (or SIGTERM from a service manager) cancels in-flight page
	// requests instead of killing the process mid-write. The packer only
	// publishes a completed archive, so an interrupted run leaves no file that
	// could be mistaken for a finished download.
	//
	// sigCtx is the user-interrupt context (checked to tell "the user stopped
	// it" from "the run hit --timeout"); ctx is what the download chain
	// honours, and it additionally carries the optional overall deadline.
	sigCtx, stop := newSignalContext()
	defer stop()

	ctx := sigCtx
	if overallTimeout > 0 {
		var cancelTimeout context.CancelFunc
		ctx, cancelTimeout = context.WithTimeout(sigCtx, overallTimeout)
		defer cancelTimeout()
	}
	// Every request that does not carry its own context (site identification,
	// title, chapter list) inherits this, so Ctrl+C reaches them too (P14
	// P0-1: those phases used to ignore it entirely).
	mangahttp.SetRunContext(ctx)
	defer mangahttp.SetRunContext(nil)

	if bacEnabled {
		_, cleanupBAC, bacErr := setupBAC(ctx)
		if bacErr != nil {
			errorf("Error setting up BAC rendering: %s", bacErr)
			return exitFailure
		}
		defer cleanupBAC()
	}

	runtimeURL := getUrlArg(args)
	// Distinguish "not a URL" from "unknown site" and "network problem": they
	// need different fixes, and the old code reported all three as
	// "Site not recognised" (deliverable 3).
	if u, urlErr := url.Parse(runtimeURL); urlErr != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		errorf("Error: invalid URL %q: expected a full http(s) series URL, e.g. https://example.com/manga/series", runtimeURL)
		return exitFailure
	}

	s, errs := newSite(runtimeURL, &settings)
	if s == nil {
		if len(errs) > 0 {
			errorf("Error: site could not be identified: network or access error")
			for _, err := range errs {
				errorf("  %s", describeFetchError(err))
			}
			errorf("Check the URL, your connection and the proxy (--proxy), then retry.")
		} else {
			errorf("Error: site not recognised: no adapter matches %q", runtimeURL)
			errorf("Run `manga-downloader sites` to see the recognised domains.")
		}
		return exitFailure
	}
	if len(errs) > 0 {
		// Another adapter matched, so this is context, not a failure: some
		// candidates could not be tested (usually a site being down).
		warnf("Some site adapters failed while identifying the URL (they were skipped):")
		for _, err := range errs {
			warnf("  %s", describeFetchError(err))
		}
	}
	s.InitFlags(cmd)

	// fetch series title
	title, err := s.FetchTitle()
	if err != nil {
		if sigCtx.Err() != nil {
			warnf("\nInterrupted: nothing was downloaded")
			return exitInterrupt
		}
		if ctx.Err() != nil {
			errorf("Error fetching title: %s (--timeout %s exceeded)", describeFetchError(err), overallTimeout)
			return exitFailure
		}
		errorf("Error fetching title: %s", describeFetchError(err))
		return exitFailure
	}

	// fetch all chapters
	chapters, errs := s.FetchChapters()
	if len(errs) > 0 {
		errorf("Errors fetching chapters:")
		for _, err := range errs {
			errorf("%s", describeFetchError(err))
		}
		if sigCtx.Err() != nil {
			warnf("\nInterrupted: nothing was downloaded")
			return exitInterrupt
		}
		if ctx.Err() != nil {
			errorf("--timeout %s exceeded while listing chapters", overallTimeout)
		}
		return exitFailure
	}

	chapters = chapters.SortByNumber()

	// an empty result at this point usually means the language filter matched
	// nothing (e.g. an invalid language code); without this guard the prompt
	// path below would panic indexing an empty slice
	if len(chapters) == 0 {
		warnf(noChaptersMessage(settings.Language, settings.Scanlator))
		return exitFailure
	}

	var rngs []ranges.Range
	// true only if the user typed a range; distinguishes it from the
	// synthesised "everything" range below
	rangeRequested := len(args) > 1
	// ranges argument is not provided
	if len(args) == 1 {
		if !assumeYes {
			prompt := promptui.Prompt{
				Label:     fmt.Sprintf("Do you want to download all %d chapters", len(chapters)),
				IsConfirm: true,
			}

			if _, promptErr := prompt.Run(); promptErr != nil {
				// declining the prompt is a user cancellation, not a success: a
				// script that pipes "n" must not see exit 0 with no output (P13
				// site integration, E17).
				warnf("Canceled by user; nothing was downloaded")
				return exitInterrupt
			}
		}

		// chapters is SortByNumber()-sorted, so its ends are the true
		// range: a hardcoded Begin: 1 silently dropped chapter 0 and any
		// 0.x prologue, and mislabeled series not starting at 1 (#176)
		rngs = []ranges.Range{allChaptersRange(chapters)}
		// The bundle packer takes the range from settings for the filename's
		// chapter number; leaving it empty produced names like
		// "Series  - bundle.cbz" on the download-all path.
		settings.Range = rangeString(rngs[0])
	} else {
		// ranges parsing
		settings.Range = getRangesArg(args)
		rngs, err = ranges.Parse(settings.Range)
		if err != nil {
			errorf("Error parsing ranges: %s", err)
			return exitFailure
		}
		// An empty range argument selects nothing. Say so instead of falling
		// through to "no chapters found for the specified ranges", which
		// sounds like the site was missing the chapters.
		if len(rngs) == 0 {
			warnf("No chapters requested: the range argument is empty")
			return exitFailure
		}
	}

	// some sites prune old chapters (they soft-404 to the series page), so a
	// user-typed range below the first listed chapter would silently skip
	// that part; warn only when the range was explicit, not synthesised
	if floor := chapters[0].GetNumber(); rangeRequested && requestsBelowListedFloor(rngs, floor) {
		warnf(
			"Only chapters %g and up are listed for this series; the requested chapters below that will be skipped",
			floor,
		)
	}

	// sort and filter specified ranges
	listed := len(chapters)
	firstListed, lastListed := chapters[0].GetNumber(), chapters[len(chapters)-1].GetNumber()
	chapters = chapters.FilterRanges(rngs)

	if len(chapters) == 0 {
		requestedText := settings.Range
		if requestedText == "" {
			requestedText = rangeString(rngs[0])
		}
		warnf(
			"No chapters found for the specified ranges %q: the series lists %d chapter(s), %g..%g",
			requestedText, listed, firstListed, lastListed,
		)
		return exitFailure
	}

	// Say exactly what was selected before any bytes are downloaded, so a
	// mistyped range is obvious in the log instead of only in the filenames.
	printProgress("Selected %d of %d listed chapter(s): %s\n", len(chapters), listed, chapterSelectionString(chapters))

	// download chapters
	wg := sync.WaitGroup{}
	g := make(chan struct{}, s.GetMaxConcurrency().Chapters)
	downloaded := grabber.Filterables{}

	// Per-chapter outcome bookkeeping. Chapter goroutines run concurrently, so
	// every mutation goes through mu. The exit code is derived from these
	// counters, never from "an output directory exists" (P13-M1 A3): a chapter
	// that failed to download, validate or pack must be counted as failed.
	var mu sync.Mutex
	requested := len(chapters)
	okCount, failCount := 0, 0
	// skippedCount counts --resume skips; they are successes, but the user
	// should still see how much of the run was served from disk.
	skippedCount := 0
	savedFiles := []string{}
	failedChapters := []string{}

	recordFailure := func(name string) {
		mu.Lock()
		failCount++
		failedChapters = append(failedChapters, name)
		mu.Unlock()
	}

	// partialOutcome turns "some chapters failed" into the documented code.
	partialOutcome := func() int {
		if allowPartial {
			return exitOK
		}
		return exitPartial
	}

	// Current phase for bundle mode progress. The renderer runs in its own
	// goroutine while download workers update the phase, so hand it over
	// atomically instead of sharing a plain string (P13-M1 race finding).
	var currentPhase atomic.Value
	setPhase := func(phase string) { currentPhase.Store(phase) }

	// progress bar. When stdout is not a terminal (a pipe, a log file, a CI
	// run) mpb would repaint every frame on its own line and bury the result;
	// keep the textual log clean and let the "saved file" lines tell the story.
	barOutput := io.Writer(lockedWriter{progressOutput})
	if !term.IsTerminal(int(os.Stdout.Fd())) {
		barOutput = io.Discard
	}
	p := mpb.New(
		mpb.WithWidth(40),
		mpb.WithOutput(barOutput),
		mpb.WithAutoRefresh(),
	)

	blue := color.New(color.FgBlue)

	// Get terminal width for title truncation
	termWidth := getTerminalWidth()
	mangaLen, chapterLen := calculateTitleLengths(termWidth)

	// sites like mangadex can return the same chapter multiple times, once per
	// translated language; tag each bar with its language in that case
	showLanguage := hasDuplicateChapterNumbers(chapters)

	// For bundle mode, create a single progress bar
	var bundleBar *mpb.Bar
	if settings.Bundle {
		// Calculate total pages for bundle mode
		totalPages := int64(0)
		for _, chap := range chapters {
			if ctx.Err() != nil {
				break
			}
			chapter, err := s.FetchChapter(chap)
			if err == nil && chapter != nil {
				totalPages += chapter.PagesCount
			}
		}

		// Total steps = download + archive for all pages
		bundleBar = p.AddBar(totalPages*2,
			mpb.PrependDecorators(
				// Dynamic status showing current chapter
				decor.Any(func(s decor.Statistics) string {
					if phase, ok := currentPhase.Load().(string); ok {
						return blue.Sprintf("%-30s", phase)
					}
					return ""
				}, decor.WCSyncWidthR),
				decor.CountersNoUnit("%d/%d", decor.WC{C: decor.DextraSpace}),
			),
			mpb.AppendDecorators(
				decor.Percentage(decor.WC{W: 4}), // W: 4 to remove space before %
				// Status at the end to prevent shifting
				decor.Any(func(s decor.Statistics) string {
					if s.Current >= s.Total {
						return blue.Sprintf(" bundling ")
					}
					return blue.Sprintf(" downloading")
				}, decor.WC{W: 10}),
			),
		)
		setPhase("Gathering info...")
	}

launch:
	for _, chap := range chapters {
		select {
		case g <- struct{}{}:
		case <-ctx.Done():
			break launch
		}

		wg.Add(1)

		go func(chap grabber.Filterable) {
			defer wg.Done()

			if ctx.Err() != nil {
				<-g
				return
			}

			chapter, err := s.FetchChapter(chap)
			if err != nil {
				errorf("- error fetching chapter %s: %s", chap.GetTitle(), describeFetchError(err))
				recordFailure(chap.GetTitle())
				<-g
				return
			}

			// generate the filename for the chapter
			filename, err := packer.NewFilenameFromTemplate(s.GetFilenameTemplate(), packer.NewChapterFileTemplateParts(title, chapter))
			if err != nil {
				errorf("- error creating filename for chapter %s: %s", chapter.GetTitle(), err.Error())
				recordFailure(chapter.GetTitle())
				<-g
				return
			}
			if settings.Format != packer.FormatRaw {
				// raw format writes a folder, not a single file
				filename += ".cbz"
			}

			// --resume: a chapter that is already archived, verified and
			// readable is done. Skipping it is reported (never silent) and
			// counted as a success, so an interrupted 900-chapter run can be
			// resumed without re-downloading the 400 finished ones.
			if resumeDownloads && !settings.Bundle {
				if path, ok, resumeErr := packer.ExistingChapterArchive(settings.OutputDir, s, chapter); ok {
					warnf("- %s: already archived, skipping (%s)", chapter.GetTitle(), filepath.Base(path))
					mu.Lock()
					savedFiles = append(savedFiles, filepath.Base(path))
					okCount++
					skippedCount++
					mu.Unlock()
					<-g
					return
				} else if resumeErr != nil {
					// The archive is there but cannot be trusted (truncated,
					// bad CRC). Move it aside instead of deleting it: the
					// re-download then takes the canonical name back, and the
					// damaged bytes stay available for inspection.
					if quarantine, qErr := quarantineArchive(path); qErr != nil {
						warnf("- %s: existing archive is damaged (%s) and could not be moved aside: %s", chapter.GetTitle(), resumeErr, qErr)
					} else {
						warnf("- %s: existing archive was damaged (%s); moved it to %s and downloading it again", chapter.GetTitle(), resumeErr, filepath.Base(quarantine))
					}
				}
			}

			var bar *mpb.Bar
			if !settings.Bundle {
				// For non-bundle mode, create a single bar per chapter that combines download + archive
				// (using the fetched chapter, whose title includes the chapter number)
				barTitle := chapterBarTitle(title, chapter, mangaLen, chapterLen, showLanguage)
				// Total steps = pages (download) + pages (archive)
				total := chapter.PagesCount * 2
				bar = p.AddBar(total,
					mpb.PrependDecorators(
						decor.Name(barTitle, decor.WCSyncWidthR),
						decor.CountersNoUnit("%d/%d", decor.WC{C: decor.DextraSpace}),
					),
					mpb.AppendDecorators(
						decor.Percentage(decor.WC{W: 4}), // W: 4 to remove space before %
						// Status at the end to prevent shifting
						decor.Any(func(s decor.Statistics) string {
							if s.Current >= total/2 {
								return blue.Sprintf(" archiving ")
							}
							return blue.Sprintf(" downloading") // Add space before status
						}, decor.WC{W: 10}),
					),
				)
			} else {
				bar = bundleBar
				setPhase(fmt.Sprintf("Downloading %s", chapter.GetTitle()))
			}

			files, err := downloader.FetchChapterContext(ctx, s, chapter, func(page int, idx int, err error) {
				if err != nil {
					if !settings.Bundle {
						bar.SetCurrent(int64(idx))
					}
					errorf("- error downloading page %d: %s", idx+1, describeFetchError(err))
				} else {
					// Increment by 1 since we're processing one page at a time
					bar.IncrBy(1)
				}
			})
			if err != nil {
				errorf("- error downloading chapter %s: %s", chapter.GetTitle(), describeFetchError(err))
				if !settings.Bundle {
					bar.Abort(false)
				}
				// A cancelled run is reported by the ctx check after wg.Wait,
				// not as a chapter failure: the user caused it, the site did
				// not fail.
				if ctx.Err() == nil {
					recordFailure(chapter.GetTitle())
				}
				<-g
				return
			}

			if ctx.Err() != nil {
				if !settings.Bundle {
					bar.Abort(false)
				}
				<-g
				return
			}

			// A page that was an inline banner ad is dropped, not packed; say
			// so, because "fewer files than pages" must never be a silent
			// difference between what the site listed and what was archived.
			if skipped := int(chapter.PagesCount) - len(files); skipped > 0 {
				warnf("- %s: skipped %d inline ad strip(s)", chapter.GetTitle(), skipped)
			}

			d := &packer.DownloadedChapter{
				Chapter: chapter,
				Files:   files,
			}

			if !settings.Bundle {
				saved, err := packer.PackSingle(ctx, settings.OutputDir, s, d, func(page, _ int) {
					bar.IncrBy(1) // Increment archive progress
				})
				if err != nil {
					errorf("- error creating archive for chapter %s: %s", chapter.GetTitle(), err.Error())
					recordFailure(chapter.GetTitle())
				} else {
					mu.Lock()
					okCount++
					savedFiles = append(savedFiles, saved)
					mu.Unlock()
					printProgress("- %s %s\n", color.GreenString("saved file"), color.HiBlackString(saved))
				}
				if !bar.Completed() {
					// the bar can no longer reach its total (packing failed or
					// pages were skipped); mark it done so p.Wait() won't hang
					bar.Abort(false)
				}
			} else {
				// For bundle mode, increment archive progress
				bar.IncrBy(int(chapter.PagesCount))
				// avoid adding it to memory if we're not gonna use it
				mu.Lock()
				downloaded = append(downloaded, d)
				okCount++
				mu.Unlock()
			}

			// release guard
			<-g
		}(chap)
	}
	// wait for all routines to finish
	wg.Wait()
	close(g)

	if ctx.Err() != nil {
		if sigCtx.Err() != nil {
			warnf("\nInterrupted: no incomplete archive was kept")
			return exitInterrupt
		}
		errorf("\nStopped: --timeout %s exceeded; no incomplete archive was kept", overallTimeout)
		return exitFailure
	}

	if !settings.Bundle {
		// let the render loop paint the final state of the bars before
		// exiting; without this, fast packing (e.g. raw folders) ends with
		// the last painted frame stuck at whatever the previous refresh saw
		p.Wait()
		if okCount == 0 {
			errorf("No chapter could be downloaded")
			return exitFailure
		}
		// A chapter counted as saved must still be usable on disk: a packer
		// that returned a name but published nothing (or a truncated zip)
		// would otherwise pass. Raw format saves a directory, so verifySavedArchive
		// accepts directories.
		for _, f := range savedFiles {
			if verifyErr := verifySavedArchive(filepath.Join(settings.OutputDir, f)); verifyErr != nil {
				errorf("- %s", verifyErr)
				recordFailure(f)
			}
		}
		if failCount > 0 {
			errorf("%d of %d chapters failed", failCount, requested)
			for _, name := range failedChapters {
				errorf("- %s", name)
			}
			return partialOutcome()
		}
		if skippedCount > 0 {
			warnf("%d of %d chapters were already archived and were skipped (--resume)", skippedCount, requested)
		}
		return exitOK
	}

	// resort downloaded
	downloaded = downloaded.SortByNumber()

	dc := []*packer.DownloadedChapter{}
	tp := 0
	// convert slice back to DownloadedChapter
	for _, d := range downloaded {
		chapter := d.(*packer.DownloadedChapter)
		dc = append(dc, chapter)
		tp += int(chapter.PagesCount)
	}

	if len(dc) == 0 {
		if bundleBar != nil && !bundleBar.Completed() {
			bundleBar.Abort(false)
		}
		p.Wait()
		errorf("No chapter could be downloaded; nothing was bundled")
		return exitFailure
	}

	// A bundle that is missing chapters must not be named as if it held the
	// whole requested range (P13-M1: "bundle content ≠ name" was a P1 defect).
	// The name carries the real span plus a "-partial" marker, and the run
	// reports the gap instead of pretending the range is complete.
	complete := failCount == 0 && len(dc) == requested
	bundleRange := settings.Range
	if !complete {
		bundleRange = bundledChaptersRange(dc)
		setPhase(fmt.Sprintf("Creating PARTIAL bundle for chapters %s", bundleRange))
	} else {
		setPhase(fmt.Sprintf("Creating bundle for chapters %s", bundleRange))
	}

	filename, err := packer.PackBundle(ctx, settings.OutputDir, s, dc, bundleRange, func(page, _ int) {
		if bundleBar != nil {
			bundleBar.IncrBy(page)
		}
	})

	if bundleBar != nil && !bundleBar.Completed() {
		// failed chapters leave the bundle bar short of its total; mark it
		// done so p.Wait() won't hang
		bundleBar.Abort(false)
	}
	// flush the final render before printing the outcome
	p.Wait()

	if err != nil {
		errorf(err.Error())
		if ctx.Err() != nil {
			if sigCtx.Err() != nil {
				warnf("\nInterrupted: no incomplete archive was kept")
				return exitInterrupt
			}
			errorf("Stopped: --timeout %s exceeded; no incomplete archive was kept", overallTimeout)
			return exitFailure
		}
		return exitFailure
	}
	if verifyErr := verifySavedArchive(filepath.Join(settings.OutputDir, filename)); verifyErr != nil {
		errorf("Bundle was reported as saved but is not usable: %s", verifyErr)
		return exitFailure
	}

	fmt.Printf("- %s %s\n", color.GreenString("saved file"), color.HiBlackString(filename))
	if !complete {
		warnf("Bundle is incomplete: %d of %d requested chapters", len(dc), requested)
		for _, name := range failedChapters {
			warnf("- missing: %s", name)
		}
		return partialOutcome()
	}
	return exitOK
}

// bundledChaptersRange names a bundle by the chapters it actually contains:
// the real first-last span plus a "-partial" suffix, so a bundle missing
// chapters can never be mistaken for the requested range. Chapters sharing a
// number are collapsed, which is what the span means anyway.
func bundledChaptersRange(dc []*packer.DownloadedChapter) string {
	nums := make([]float64, 0, len(dc))
	for _, d := range dc {
		nums = append(nums, d.GetNumber())
	}
	sort.Float64s(nums)
	span := fmt.Sprintf("%g", nums[0])
	if last := nums[len(nums)-1]; last != nums[0] {
		span = fmt.Sprintf("%g-%g", nums[0], last)
	}
	return span + "-partial"
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	cc.Init(&cc.Config{
		RootCmd:       rootCmd,
		Headings:      cc.HiCyan + cc.Bold,
		Commands:      cc.HiYellow + cc.Bold,
		Aliases:       cc.Bold + cc.Italic,
		CmdShortDescr: cc.HiRed,
		ExecName:      cc.Bold,
		Flags:         cc.Bold,
		FlagsDescr:    cc.HiMagenta,
		FlagsDataType: cc.Italic,
	})

	if err := rootCmd.Execute(); err != nil {
		// Errors belong on stderr: stdout must stay parseable for --json.
		// Cobra's SilenceErrors/SilenceUsage are on (see rootCmd), so this is
		// the single place the message is printed instead of "Error:" + usage +
		// the error again.
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		exit(1)
	}
}

// init sets the flags for the root command
func init() {
	rootCmd.Flags().BoolVarP(&settings.Bundle, "bundle", "b", false, "bundle all specified chapters into a single file")
	rootCmd.Flags().Uint8VarP(&settings.MaxConcurrency.Chapters, "concurrency", "c", 5, "number of concurrent chapter downloads, hard-limited to 5")
	rootCmd.Flags().Uint8VarP(&settings.MaxConcurrency.Pages, "concurrency-pages", "C", 10, "number of concurrent page downloads, hard-limited to 10")
	rootCmd.Flags().StringVarP(&settings.Language, "language", "l", "", "only download the specified language")
	rootCmd.Flags().StringVarP(&settings.Scanlator, "scanlator", "s", "", `only download the specified scanlation group, for sites hosting several versions of the same chapters ("all" downloads every group's)`)
	rootCmd.Flags().StringVarP(&settings.FilenameTemplate, "filename-template", "t", packer.FilenameTemplateDefault, "template for the resulting filename")
	rootCmd.Flags().StringVarP(&settings.Format, "format", "f", packer.FormatCBZ, "output format: cbz or raw (a folder with the images)")
	rootCmd.Flags().StringVar(&settings.ConvertImages, "convert-images", grabber.ConvertImagesDefault, `comma-separated source image formats to convert to jpeg for e-reader compatibility: "avif", "webp" or "none"`)
	rootCmd.Flags().BoolVar(&settings.BrowserVisible, "browser-visible", false, "open the browser window from the start (it opens automatically anyway when a headless attempt hits a challenge)")
	rootCmd.Flags().DurationVar(&settings.BrowserVisibleTimeout, "browser-visible-timeout", 5*time.Minute, "how long a visible-browser attempt may run; 0 disables the headless→visible escalation so challenges fail fast in unattended runs")
	// Persistent, so a subcommand that makes requests (search) accepts the same
	// flag the root help advertises as "used for all requests".
	rootCmd.PersistentFlags().StringVarP(&settings.Proxy, "proxy", "x", "", `HTTP/SOCKS5 proxy used for all requests (and the browser), e.g. "socks5h://127.0.0.1:10808"; socks5h resolves hostnames through the proxy`)
	rootCmd.Flags().Uint8VarP(&settings.Retry, "retry", "r", 1, "number of retries for failed page downloads, hard-limited to 3 (0 disables retrying)")
	rootCmd.Flags().BoolP("version", "v", false, "show version information (alias of the version command)")
	// Partial results are marked in the output name ("-partial"); the flag only
	// decides whether a partial run exits 0 or 3. Default keeps failures loud.
	rootCmd.Flags().BoolVar(&allowPartial, "allow-partial", false, "exit 0 when only some chapters could be downloaded (output is still marked as partial)")
	// An overall deadline for the whole run. 0 keeps the historical behaviour
	// (no limit); every individual request is still bounded by its own timeout.
	rootCmd.Flags().DurationVar(&overallTimeout, "timeout", 0, "overall time limit for the whole run, e.g. 30m or 2h (0 = no limit)")
	// Resume skips chapters whose archive already exists and passes an
	// integrity check, so re-running an interrupted multi-chapter download
	// does not download everything again. Off by default: an explicit download
	// request should produce a fresh archive unless asked otherwise.
	rootCmd.Flags().BoolVar(&resumeDownloads, "resume", false, "skip chapters whose archive already exists and is intact (single-chapter mode)")
	// BAC integration: render specific pages in the local Browser Automation
	// Core daemon when the plain HTTP client is filtered or gets an empty SPA
	// shell. Opt-in by design - --bac-render lists the URL prefixes that are
	// allowed to take the slower path.
	rootCmd.Flags().BoolVar(&bacEnabled, "bac", false, "render --bac-render URLs in the local BAC browser instead of plain HTTP")
	rootCmd.Flags().StringVar(&bacURL, "bac-url", bac.DefaultURL, "BAC daemon base URL")
	rootCmd.Flags().StringVar(&bacTokenFile, "bac-token-file", "", "BAC daemon.json holding the bearer token (default: $BAC_DAEMON_JSON)")
	rootCmd.Flags().StringVar(&bacRender, "bac-render", "", `comma-separated URL prefixes to render through BAC, e.g. "https://taiyo.moe/series/,https://www.mangahere.cc/manga/"`)
	// Config file and environment variables: resolved in PreRunE so the
	// precedence (CLI > env > file > default) applies to the download command
	// only; subcommands such as sites/catalog keep their own flags untouched.
	rootCmd.PersistentFlags().StringVar(&configFileFlag, "config", "", `config file (default: $MANGA_DOWNLOADER_CONFIG or <user-config-dir>/manga-downloader/config.json)`)
	rootCmd.PreRunE = func(cmd *cobra.Command, args []string) error {
		if v, _ := cmd.Flags().GetBool("version"); v {
			return nil
		}
		return applyConfig(cmd)
	}
	// -y/--yes skips the interactive "download all chapters?" confirmation;
	// without it the prompt (and exit 130 on decline) is unchanged.
	rootCmd.Flags().BoolVarP(&assumeYes, "yes", "y", false, "download all chapters without asking for confirmation")
	// set as persistent, so version command does not complain about the -o flag set via docker
	rootCmd.PersistentFlags().StringVarP(&settings.OutputDir, "output-dir", "o", "./", "output directory for the downloaded files")
}

// quarantineArchive moves a damaged archive out of the way so a re-download can
// publish under the canonical name. It never deletes: the bytes are preserved as
// "<name>.corrupt" (or "<name>.corrupt-2", ... when that name is taken).
func quarantineArchive(path string) (string, error) {
	for i := 1; i <= 100; i++ {
		target := path + ".corrupt"
		if i > 1 {
			target = fmt.Sprintf("%s.corrupt-%d", path, i)
		}
		if _, err := os.Lstat(target); err == nil {
			continue
		}
		if err := os.Rename(path, target); err != nil {
			return "", err
		}
		return target, nil
	}
	return "", fmt.Errorf("too many quarantined copies next to %s", filepath.Base(path))
}

// exit closes the shared browser (if any was started) before exiting,
// otherwise the Chrome process would be left running in the background
// applyProxy routes the shared HTTP client (and the browser) through
// settings.Proxy. The download path and `search` both call it, so the flag
// described as "used for all requests" really does apply to both instead of
// being accepted by one command and rejected by the other.
func applyProxy() error {
	if settings.Proxy == "" {
		return nil
	}
	if err := mangahttp.SetProxy(settings.Proxy); err != nil {
		return err
	}
	browser.SetProxy(settings.Proxy)
	return nil
}

func exit(code int) {
	browser.Close()
	os.Exit(code)
}

func colorizeHelp(help string) string {
	// command in yellow
	yre := regexp.MustCompile(`manga-downloader|nada`)
	help = yre.ReplaceAllStringFunc(help, func(s string) string {
		return color.YellowString(s)
	})

	// arguments in gray
	gre := regexp.MustCompile(`http[^ ]*|[\d]+-[\d,-]+`)
	help = gre.ReplaceAllStringFunc(help, func(s string) string {
		return color.HiBlackString(s)
	})

	// --arguments in blue
	bre := regexp.MustCompile(`((--language|--bundle)( es)?)`)
	help = bre.ReplaceAllStringFunc(help, func(s string) string {
		return color.HiBlueString(s)
	})

	return help
}

// rangeString renders a range the way the user would type it.
func rangeString(r ranges.Range) string {
	if r.Begin == r.End {
		return fmt.Sprintf("%g", r.Begin)
	}
	return fmt.Sprintf("%g-%g", r.Begin, r.End)
}

// chapterSelectionString compresses the selected chapter numbers for the
// pre-download line: consecutive integers become "a-b", while decimals and gaps
// stay explicit ("1-3, 5, 7.5").
func chapterSelectionString(chapters grabber.Filterables) string {
	numbers := make([]float64, 0, len(chapters))
	for _, chapter := range chapters {
		numbers = append(numbers, chapter.GetNumber())
	}
	sort.Float64s(numbers)

	unique := numbers[:0]
	for _, number := range numbers {
		if len(unique) == 0 || unique[len(unique)-1] != number {
			unique = append(unique, number)
		}
	}

	parts := make([]string, 0, len(unique))
	for i := 0; i < len(unique); {
		j := i
		for j+1 < len(unique) && unique[j+1] == unique[j]+1 {
			j++
		}
		if j > i {
			parts = append(parts, fmt.Sprintf("%g-%g", unique[i], unique[j]))
		} else {
			parts = append(parts, fmt.Sprintf("%g", unique[i]))
		}
		i = j + 1
	}

	return strings.Join(parts, ", ")
}

func getRangesArg(args []string) string {
	if len(args) == 1 {
		return ""
	}

	if strings.HasPrefix(args[0], "http") {
		return args[1]
	}

	return args[0]
}

func getUrlArg(args []string) string {
	if len(args) == 1 {
		return args[0]
	}

	if strings.HasPrefix(args[0], "http") {
		return args[0]
	}

	return args[1]
}

// getTerminalWidth returns the current terminal width or a default value if it can't be determined
func getTerminalWidth() int {
	width, _, err := term.GetSize(int(syscall.Stdin))
	if err != nil {
		return 80 // default terminal width
	}
	return width
}

// calculateTitleLengths calculates how much space to allocate for manga and chapter titles
func calculateTitleLengths(termWidth int) (mangaLen, chapterLen int) {
	// Reserve space for other elements in the progress bar:
	// - status (e.g. "downloading", "archiving", etc.): ~15 chars
	// - progress counter (e.g. "123/456"): ~10 chars
	// - percentage: ~5 chars
	// - decorators (spaces, colons, etc.): ~5 chars
	reservedSpace := 35
	availableSpace := termWidth - reservedSpace

	// Allocate 60% to manga title and 40% to chapter title if there's enough space
	if availableSpace > 20 {
		mangaLen = (availableSpace * 60) / 100
		chapterLen = (availableSpace * 40) / 100
	} else {
		// If space is very limited, use minimal lengths
		mangaLen = 10
		chapterLen = 10
	}

	return
}

// truncateString truncates the input string at a specified maximum length
// without cutting words. It finds the last space within the limit and truncates there.
// Length is counted in runes, so multi-byte titles are never split mid-character.
func truncateString(input string, maxLength int) string {
	if maxLength <= 0 {
		return ""
	}

	runes := []rune(input)
	if len(runes) <= maxLength {
		return input
	}

	// Find the last space before maxLength
	truncated := string(runes[:maxLength])
	truncationPoint := strings.LastIndex(truncated, " ")
	if truncationPoint == -1 {
		// No spaces found, force to maxLength (cuts the word)
		return truncated + "..."
	}

	// Return substring up to the last found space
	return truncated[:truncationPoint] + "..."
}

// chapterBarTitle builds the label of a chapter's progress bar from the fetched
// chapter data. When showLanguage is set (multiple versions of the same chapter
// are being downloaded, e.g. one per translated language), the chapter language
// is appended after the title so same-numbered bars can be told apart. The tag
// is added after truncation so it never gets cut off.
func chapterBarTitle(seriesTitle string, chapter *grabber.Chapter, mangaLen, chapterLen int, showLanguage bool) string {
	chapTitle := truncateString(chapter.GetTitle(), chapterLen)
	if showLanguage && chapter.Language != "" {
		chapTitle += " [" + chapter.Language + "]"
	}

	return fmt.Sprintf("%s - %s:", truncateString(seriesTitle, mangaLen), chapTitle)
}

// requestsBelowListedFloor reports whether any requested range starts below
// the first chapter the site lists. It only flags the gap, not the cause —
// pruning, a continuation series, and a --language/--scanlator filter can
// all produce a nonzero floor. Floors of 0 or 1 mean the list already starts
// at the beginning, so nothing is missing below them.
func requestsBelowListedFloor(rngs []ranges.Range, floor float64) bool {
	if floor <= 1 {
		return false
	}
	for _, r := range rngs {
		if r.Begin < floor {
			return true
		}
	}

	return false
}

// allChaptersRange builds the range that covers every listed chapter when
// the user answers "yes" to the "download all" prompt. chapters must already
// be SortByNumber()-sorted, so its ends are the true floor and ceiling —
// assuming Begin: 1 instead silently dropped chapter 0 and any 0.x prologue,
// and misidentified the floor for any series not starting at chapter 1 (#176)
func allChaptersRange(chapters grabber.Filterables) ranges.Range {
	return ranges.Range{
		Begin: chapters[0].GetNumber(),
		End:   chapters[len(chapters)-1].GetNumber(),
	}
}

// noChaptersMessage builds the error message shown when a fetch returns no
// chapters, pointing at whichever filter was set
func noChaptersMessage(language, scanlator string) string {
	switch {
	case language != "":
		return fmt.Sprintf(
			"No chapters found for language %q (perhaps the site uses a different language code, e.g. %q for Latin American Spanish)",
			language, "es-la",
		)
	case scanlator != "":
		return fmt.Sprintf("No chapters found for scanlation group %q", scanlator)
	}

	return "No chapters found"
}

// hasDuplicateChapterNumbers reports whether the same chapter number appears
// more than once in *different* languages, which happens when a site returns
// one entry per translated language for the same chapter. Duplicates sharing a
// language (e.g. one entry per scanlation group, under --scanlator all) are
// already told apart by their titles, so tagging them all with the same
// language code would only eat into the width the title has to do it.
func hasDuplicateChapterNumbers(chapters grabber.Filterables) bool {
	seen := map[float64]string{}
	for _, c := range chapters {
		lang := ""
		// not part of Filterable: only the sites that list one entry per
		// language have a language to report before the chapter is fetched
		if l, ok := c.(interface{ GetLanguage() string }); ok {
			lang = l.GetLanguage()
		}
		if prev, dup := seen[c.GetNumber()]; dup && prev != lang {
			return true
		}
		seen[c.GetNumber()] = lang
	}

	return false
}

func toMetaFunc(c *color.Color) func(string) string {
	return func(s string) string {
		return c.Sprint(s)
	}
}
