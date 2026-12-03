#!/usr/bin/env python3
"""Produce patched-b/tcb.go: fork JSON chapter list support (paginated).

Reads patched-b/tcb.go (a verbatim copy of grabber/tcb.go), replaces the final
selector + return of Tcb.Test with a version that also reads the
window.getChaptersUrl JSON endpoint, and writes the file back.

The endpoint is paginated (10 rows/page, data.last_page): fetching only page 1
silently limits the series to its newest 10 chapters, so the extension walks
every page.

Only for an out-of-tree proof build via `go build -overlay`; the repository copy
of grabber/tcb.go is never touched.
"""
from pathlib import Path

HERE = Path(__file__).resolve().parent
TARGET = HERE / "patched-b" / "tcb.go"

OLD = '''\tt.chaps = body.Find("li.wp-manga-chapter")
\treturn t.chaps.Length() > 0, nil
}'''

NEW = '''\tt.chaps = body.Find("li.wp-manga-chapter, div.wp-manga-chapter")
\tif t.chaps.Length() > 0 {
\t\treturn true, nil
\t}

\t// Some Madara forks ship the chapter list only through a JSON endpoint the
\t// theme declares in inline JS:
\t//   window.getChaptersUrl = '.../api/comics/<slug>/chapters'
\t// The standard /ajax/chapters route is absent and the series page renders an
\t// empty list ("Loading chapters..."), yet the chapter pages themselves stay
\t// stock Madara (div.reading-content img). Read the declared endpoint and
\t// synthesise the rows the rest of the adapter already understands.
\tif api := declaredChaptersURL(body); api != "" {
\t\tif chaps, err := declaredChapters(api, t.URL); err == nil && chaps.Length() > 0 {
\t\t\tt.chaps = chaps
\t\t\treturn true, nil
\t\t}
\t}
\treturn false, nil
}

var declaredChaptersRe = regexp.MustCompile(`getChaptersUrl\\s*=\\s*['"]([^'"]+)['"]`)

// declaredChaptersURL returns the JSON chapter endpoint a Madara fork declares
// in its series page, or "" when the page is stock Madara.
func declaredChaptersURL(body *goquery.Document) string {
\thtml, err := body.Html()
\tif err != nil {
\t\treturn ""
\t}
\tif m := declaredChaptersRe.FindStringSubmatch(html); m != nil {
\t\treturn strings.TrimRight(m[1], "/")
\t}
\treturn ""
}

// declaredChapters turns the fork's paginated JSON chapter list into the same
// li.wp-manga-chapter rows a stock Madara page renders. The endpoint returns 10
// rows per page and reports last_page; stopping at page 1 would hide every
// chapter but the ten newest, so every page is walked.
func declaredChapters(api, seriesURL string) (*goquery.Selection, error) {
\tbase := strings.TrimRight(seriesURL, "/")
\tvar sb strings.Builder
\tsb.WriteString("<html><body><ul>")
\tadded := 0
\tfor page := 1; page <= 200; page++ {
\t\tu := api
\t\tif page > 1 {
\t\t\tu = fmt.Sprintf("%s?page=%d", api, page)
\t\t}
\t\ttext, err := http.GetText(http.RequestParams{
\t\t\tURL:     u,
\t\t\tHeaders: map[string]string{"X-Requested-With": "XMLHttpRequest"},
\t\t})
\t\tif err != nil {
\t\t\tif added > 0 {
\t\t\t\tbreak
\t\t\t}
\t\t\treturn nil, err
\t\t}
\t\tvar payload struct {
\t\t\tSuccess bool `json:"success"`
\t\t\tData    struct {
\t\t\t\tChapters []struct {
\t\t\t\t\tChapterName string `json:"chapter_name"`
\t\t\t\t\tChapterSlug string `json:"chapter_slug"`
\t\t\t\t} `json:"chapters"`
\t\t\t\tCurrentPage int `json:"current_page"`
\t\t\t\tLastPage    int `json:"last_page"`
\t\t\t} `json:"data"`
\t\t}
\t\tif err := json.Unmarshal([]byte(text), &payload); err != nil {
\t\t\treturn nil, err
\t\t}
\t\tif len(payload.Data.Chapters) == 0 {
\t\t\tbreak
\t\t}
\t\tfor _, c := range payload.Data.Chapters {
\t\t\tname := c.ChapterName
\t\t\tif name == "" {
\t\t\t\tname = c.ChapterSlug
\t\t\t}
\t\t\tfmt.Fprintf(&sb, `<li class="wp-manga-chapter"><a href=%q>%s</a></li>`,
\t\t\t\tbase+"/"+c.ChapterSlug+"/", name)
\t\t\tadded++
\t\t}
\t\tif payload.Data.LastPage == 0 || page >= payload.Data.LastPage {
\t\t\tbreak
\t\t}
\t}
\tif added == 0 {
\t\treturn nil, fmt.Errorf("no chapters at %s", api)
\t}
\tsb.WriteString("</ul></body></html>")
\tdoc, err := goquery.NewDocumentFromReader(strings.NewReader(sb.String()))
\tif err != nil {
\t\treturn nil, err
\t}
\treturn doc.Find("li.wp-manga-chapter"), nil
}'''


def main():
    s = TARGET.read_text()
    n = s.count(OLD)
    if n != 1:
        raise SystemExit(f"expected exactly one anchor, found {n}")
    TARGET.write_text(s.replace(OLD, NEW, 1))
    print(f"patched {TARGET}")


if __name__ == "__main__":
    main()
