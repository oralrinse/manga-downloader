# Windows shipped-candidate acceptance

## Verdict

**PASS 11 / FAIL 1 / NOT-TESTED 1 / NOT-TESTED (unsafe) 0.** The one FAIL is case 5: Windows' directory `+R` attribute did not deny writes. This does not establish a product defect because `attrib +R` is not an ACL write denial. No crash, silent overwrite, or unexplained residue was observed. Case 13 was not tested because the noninteractive harness could not inject a genuine console Ctrl+C; force-kill was not treated as equivalent.

Candidate SHA-256: `03EB283A7CD1AE0701EEC0335053DE73D814A14C2B857D973535D7E593E8A323`  
Verifier SHA-256: `0FBBD58A41C04C87A5A3913286B8C69396952BDEF616465382CF1C63FB823507`

All candidate runs used the copy under `%TEMP%\win3\bin` and a throwaway `USERPROFILE`. Live download baseline: public Guya/Cubari `Oshi-no-Ko`, with `-x http://127.0.0.1:10808`.

| Case | Result | Exit | Evidence and assessment |
|---:|---|---:|---|
| 1 CJK + spaces in `-o` | PASS | 0 | `"- saved file Oshi no Ko 1 - Mother and Child.cbz"`; inventory shows a 34,371,411-byte CBZ under `我的 漫画\out`. |
| 2 path >260 characters | PASS | 0 | Output directory length was 279; `"- saved file Oshi no Ko 1 - Mother and Child.cbz"`. |
| 3 reserved device-name templates | PASS | 0/0 | Produced `CON 1.cbz` and `Oshi no Ko\aux 1.cbz`. Neither component is exactly the reserved device name `CON`/`AUX`; no device endpoint was opened. The slash intentionally became a subdirectory. |
| 4 existing same name | PASS | 0/0 | Second run said `"- saved file Oshi no Ko 1 - Mother and Child v2.cbz"`; both hashes were identical and the original remained. |
| 5 `attrib +R` directory | FAIL | 0 | Despite `"ATTRIB_BEFORE: R"`, it said `"- saved file Oshi no Ko 1 - Mother and Child.cbz"`. Expected clean denial was not obtained. This is an invalid Windows write-denial setup, not a demonstrated app defect. |
| 6 `-o` is existing file | PASS | 1 | Clean error: `"Error: cannot create output directory ... afile.txt"`; original file remained a `System.IO.FileInfo`, no archive. |
| 7 `--resume` after deletion | PASS | 0/0 | After logged deletion, rerun said `"- saved file Oshi no Ko 1 - Mother and Child.cbz"`; it re-downloaded. |
| 8 `--resume` truncated CBZ | PASS | 0/0 | `"existing archive was damaged ... moved it to ... .cbz.corrupt and downloading it again"`, then saved a fresh CBZ; corrupt copy was preserved. |
| 9 verifier four inputs | PASS | 0/1/1/1 | Valid: `"OK"`; truncated, fake and empty: `"FAIL ... cannot open as zip: zip: not a valid zip file"`. |
| 10 emoji template | PASS | 0/0 | `"- saved file Oshi no Ko 😀 1.cbz"`; verifier returned `"OK"`. |
| 11 range forms | PASS | see notes | `1`, `1-2`, `2,4`, and reversed `4-2` exited 0; `4-2` normalized to `2-4`. `0` and `999` exited 1 with `No chapters found`; `abc` exited 1 with `invalid range`. |
| 12 bundle `1-2 -b` | PASS | 0/0 | One 58,015,043-byte `Oshi no Ko 1-2 - bundle.cbz`; verifier returned `"OK"`. |
| 13 interrupt handling | NOT-TESTED | N/A | No reliable genuine Ctrl+C injection in the noninteractive harness. Force termination was rejected as non-equivalent. |

No unsafe disk-full, protected system-volume, or missing-UNC test was attempted. No WSL/Go/build command was run.
