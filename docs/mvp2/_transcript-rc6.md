# Release candidate `ef29fea` — clean-environment acceptance

`env -i` with an empty `HOME=/tmp/home6`, working directory `/tmp/clean6`, no
repository on the path, no user profile store, no `/tmp` history. Binary used:
`artifacts/manga-downloader-cbz/mvp2-dist-ef29fea/manga-downloader-linux-amd64`.

| step | command | result |
|---|---|---|
| version | `manga-downloader --version` | `ef29fea (v1.9.5-mvp2)` |
| site directory | `manga-downloader sites` | table prints; 4uscans.com … `identified` |
| download | `manga-downloader "https://www.zazamanga.com/manga/confessional-sex" 1 -f cbz -o /tmp/clean6 -x … -C 3` | exit 0, `Confessional Sex 1 - Chapter 1.cbz`, sha256 `4419cfeb7456e594ba3ea42d5b5a7e162a361ee3be237ac753c5381a500ffee6`, identical to the promoted L8 evidence |
| verify | `verify-cbz /tmp/clean6/*.cbz` | `OK` |
| profile store | `ls -A /tmp/home6 \| wc -l` | `0` — nothing written into an empty HOME |

`zazamanga.com` is used deliberately: it is one of the two sites this
candidate's parser fix unlocked, so the acceptance run exercises the change
rather than a site that already worked.

Not exercised on this candidate: the Windows native run (the `windows-amd64`
artifact is built and hashed but was not executed this time), arm64 (build-only,
no aarch64 hardware or qemu on this machine), BAC, profile authentication, and
the chapter-range / resume paths already covered by section 12's predecessor.
