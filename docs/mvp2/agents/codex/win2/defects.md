# Real defects

## Subdirectory filename templates fail on Windows

The candidate does not create the rendered template's parent directory before opening its temporary `.part` archive. A supported subdirectory template therefore exits 1 and produces no CBZ.

Reproduction:

```powershell
& 'H:\PersonalComputerSoftware\Code\artifacts\manga-downloader-cbz\mvp2-dist-43417d4\manga-downloader-windows-amd64.exe' `
  -x 'http://127.0.0.1:10808' `
  -o "$env:TEMP\manga-win2-subdir-repro" `
  -t '{{.Series}}/{{.Number}}' `
  'https://manhua.zaimanhua.com/details/81759' 1
```

Exact Windows error text observed:

```text
- error creating archive for chapter 第01话 女友的身体裂开了: - error saving file 女友是触手怪/1.cbz: open C:\Users\larva\AppData\Local\Temp\manga-win2-acceptance\template-subdir\女友是触手怪\.1.cbz.part-3257179644: The system cannot find the path specified.
No chapter could be downloaded
```

The `search -x/--proxy` claim holds. The literal illegal-character case also holds and leaves exactly one verified CBZ with no residue; no additional defect was found in those two exact reproductions. The subdirectory failure is a regression in the same filename-template change surface.

