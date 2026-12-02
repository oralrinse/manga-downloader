# elftoon fixtures

Trimmed real captures, used by `grabber/elftoon_test.go`. Each file keeps only
the `self.__next_f.push([1,"..."])` chunk that carries the reader payload plus
the page `<img>` tags the server rendered (all of it verbatim); the rest of the
Next.js page was dropped so the fixtures stay small.

| file | source URL | captured (UTC+8) | original bytes | original sha256 | trimmed bytes | trimmed sha256 |
|---|---|---|---|---|---|---|
| chapter-ug-ch1.html | https://elftoon.net/series/comic/urban-god-level-grandmaster/chapter/1 | 2026-12-03 02:17 | 322826 | 7614072f4b463843703a9321bc91e39194ba994669629b7a9e941f2e2aff1bf0 | 18347 | 3649781cdc823569900d96e4ee8ddbc1d13b898520054d6785b916b57e1346d2 |
| chapter-level99-ch1.html | https://elftoon.net/series/comic/i-may-be-a-beginner-but-im-actually-a-level-99-overpowered-player/chapter/1 | 2026-12-03 02:27 | 322997 | ad4e0697a3f47cf8fb3d5446bead292b95d2b54be0ed7deee71072db871c56b5 | 18339 | 77bd89c53b946d3147b9397633e10355f96a09d323b3ed02883a9c7765512592 |
| chapter-level99-ch39-locked.html | https://elftoon.net/series/comic/i-may-be-a-beginner-but-im-actually-a-level-99-overpowered-player/chapter/39 | 2026-12-03 02:17 | 293638 | f59c8baf2ea85b07931264ecc7fd640ce35b7061d0d70c145036178c2fa3cfc2 | 14567 | 45e80c232b7a50d47cce85c5538508d2fb81ba6edee2db4c25ed0a60c79ce9bc |

All captures went through the local proxy `http://127.0.0.1:10808` (the WSL
shell also exports `https_proxy`); none is a direct-egress capture.
