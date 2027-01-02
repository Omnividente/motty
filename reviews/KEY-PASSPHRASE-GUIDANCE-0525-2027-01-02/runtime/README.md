# Paste-key form: do not infer encryption status from a passphrase rejection

**Finding:** Motty v0.5.25 reuses the same validation message when the paste form cannot save a supplied passphrase for either of two stock example inputs. The old message in EN, RU, zh-CN and zh-TW says the key is not encrypted. That is accurate for an ordinary unencrypted input, but not for the stock handle container that Motty itself explicitly classifies as encrypted. This is a wording defect, not an authentication, storage or cryptographic finding.

**Source pair tested:** Motty tag v0.5.25 (annotated object `1a7587a7d6d9a3e0bd903b931711288cefd51375`, commit `f9cbeb2668f10871d34e7237a098fb63d26ee16a`), release Viva `90a2ea35b9b939cb523e87537b47ba0868df334b`. This is not the tests.yml CI Viva pin `6db0e0fe750d7e4006015565744eee84a626dc0b`.

**Measured at 1400 × 900, scale 1, in the headless source window:** the unchanged stock fixture builders from `TestPasteKeyPassphraseNotNeeded` supply the two cases. Each run submitted the actual paste form; all eight locale/input pairs left it open with zero synthetic vault entries and zero identities. For each, the entire error matched ordered, unclipped paint rows. The regression test rejects the old assertion only for a fixture explicitly marked encrypted by Motty. It does not penalize the accurate old message in the plain control.

| Language | Stable plain / stock encrypted handle | Candidate plain / stock encrypted handle | Paint rows stable → candidate (plain; handle) |
|---|---|---|---|
| en | accurate / inaccurate | accurate / accurate | 1 → 1; 1 → 1 |
| ru | accurate / inaccurate | accurate / accurate | 2 → 2; 2 → 2 |
| zh-CN | accurate / inaccurate | accurate / accurate | 1 → 1; 1 → 1 |
| zh-TW | accurate / inaccurate | accurate / accurate | 1 → 1; 1 → 1 |

**Change:** one catalog value (`KeyPassphraseNotNeeded`) in each language, no placeholders added or removed. The neutral notice explains the field action: the passphrase cannot be saved for this key, and the passphrase field should be cleared to continue. No handler, parsing, key classification or storage code changed. This candidate has not been applied to the application or published upstream.

**Controls:** stock `TestPasteKeyPassphraseNotNeeded` and `TestPasteKeyOpenSSH` passed on both source revisions, including the already-existing ordinary encrypted example that exercises wrong, omitted and correct input. The candidate's unchanged i18n test suite passed (14 top-level tests). Logs here are ordered verbatim selections of the actual test outputs; the intentional baseline regression failure is retained, not counted as a production test-suite failure.

**Limits:** synthetic, in-process inputs only. No installed or packaged client, credential, real user vault, token or physical hardware, operating-system interaction or live authentication was tested. The stock encrypted-handle fixture is classified by the application; it is not evidence that a physical device was used. Scope is the saved paste form and the observed window size, not an assertion about cryptographic behavior.

See `REPLAY.md`, the catalog-only patch, evidence test, baseline and candidate excerpts and `SHA256SUMS`.
