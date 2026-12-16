# Findings of the independent Bluefire suite

Tests that reproduce a real defect are skipped with `KNOWN <id>` and the code was **not** changed. `BF_STRICT=1 go test ./tests/invariants` turns them into failures.

## Defects

| Id | Severity | What goes wrong | Evidence |
|---|---|---|---|
| F-FQ-UTF16 | low-medium | A forensics answer saved as **UTF-16** (Notepad "Save as ... Unicode") is read as "no answer has been entered yet". `forensic.Check` splits the raw bytes, so every `ANSWER:` line is full of NULs. UTF-8 with or without a BOM, CRLF/LF, a missing final newline, lower-case `answer:`, no space after the colon, a trailing period, doubled spaces and a deleted example block all work. | `tests/invariants/forensics_files_test.go` `TestForensicsAnswerFileUTF16`; `internal/checks/forensics.go` `Check` / `answerIn`. |
| F-REV-ACCT | medium (needs a real-VM check) | On the fake host, `build.Revert` after `build.Apply` does **not** return the machine: a README account that already existed at stock keeps its new password and its new Administrators membership (`windows11-design-hard`, `winserver2022-clinic-hard`, `windows11-easy`: `tobias`/`orla`; `ubuntu2204-easy`: `orla`'s hash), and policy-store values stay set (`auditpol` entries, a Defender exclusion for `C:\`, an LSA package, AD account flags, `SeDebugPrivilege` rights). TESTING.md already says a snapshot revert is the reliable way back; the fake may exaggerate the policy part. | `tests/invariants/revert_test.go` `TestRevertRestoresStockMachine/files-accounts-groups` (the diff is in the skip message). |
| F-REV-DIRS | low | `Revert` leaves the empty directories its checks created (`/srv/samba`, `/etc/samba`, `/etc/apache2`, `c:/studio`, ...). A second `Revert` creates `/etc/samba` again. | same test, `empty-directories`. |
| F-DBG-NORMALIZE | low | The coach's debug passphrase is checked with the forensics-answer normaliser: it is case-insensitive and trailing blanks, `.`, `,` and `;` are ignored (`COACH-SECRET` and `coach-secret .` open the view). Not exploitable remotely (five wrong guesses lock the view for five minutes and a foreign Origin is refused), but a passphrase is not an answer. | `tests/invariants/server_test.go` `TestDebugViewNeedsThePassphraseAndLocksOut` (logged); `internal/engine/server.go` `DebugAllowed`. |
| F-SCHEMA-CRLF | low | `TestPublishedSchemaIsCurrent` fails on a Windows checkout with `core.autocrlf=true` ("schema ... is stale"): `.gitattributes` pins only `internal/docs/testdata`. Same fix as for the doc goldens. | `go test ./...` on a Windows laptop. |

## Coverage of the differential oracle (what is NOT proven)

The oracle fixes each scored check with an independent fixer where the test has one (21 check types, 681 of 1348 scored checks
on one seed). For the rest it uses the check's own `Revert`. After both, **72 scored checks (5 %) of 26 types still do not pass**,
so "this scenario can reach its maximum" is **not shown** for them. They are stock-weak settings that need a real fix and have
no independent fixer yet: `program.outdated` (19), `win.ad_account` (6), `win.chrome_setting` (6), `win.lsa_package` (4),
`policy.pam_pwquality` (3), `samba.setting` (3), `browser.policy`, `policy.pam_faillock`, `policy.pam_nullok`,
`policy.pam_remember`, `win.boot_dep`, `win.defender`, `win.dns_zone_transfer`, `win.exploit_protection`,
`win.service_permissions`, `win.unquoted_service_path`, `apache.*`, `mysql.setting`, `vsftpd.setting`, `bsd.rc_conf`,
`lightdm.setting`, `package.must_install`, `win.ad_*`. `BF_STRICT=1` turns each into a failure.

## Checked and fine

* The scoring rules match an independent reference model on 3000 random check sets (requires, dedupe, penalties); unknown results never move points; fixing a check never lowers the score; the advertised maximum is reachable (every check passing awards exactly the maximum) in all 30 scenarios on 3 seeds.
* The fresh build scores 0 with no penalty, and applying an independent fixer for any scored check never fines the player (30 scenarios, 2 seeds).
* Other spellings of a fix are accepted: sshd keyword case, `=` separator, quotes, CRLF, blanks; sysctl file-and-live; login.defs separators and a stricter value; CIS boundary values of Windows policy; `userdel`; group removal.
* The control page refuses `/score`, `/team`, `/start` and `/debug` posted from another origin (five wrong origins, scheme and port variants included), refuses `GET /score`, locks the debug view after five wrong passphrases, and none of `/`, `/api/report`, `/start`, `/api/round` contains a forensics answer or an injected user name.
* Group scoring (proportional and all-or-nothing) matches the rules on 1500 random groups.
* The answer-file edits above.
* Observed, not a bug: reverting a scored check whose Inject installed a package (`apache.setting` on `ubuntu2404-medium`, `samba.setting` on `debian12-hard`) uninstalls that package, which also removes the critical service another check relies on. That is correct for an undo to the stock image and is why the oracle's revert fallback is reported separately.
