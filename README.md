# CS Fair project: locally private game analytics

Status: implementation steps 1-6 code is done (game, privacy module, Go server, dashboard, tests, Python simulation and notebook). Still to do: a real iPad-to-laptop test, the course writeup, the demo video, and the proposal.

## Quick start

Prerequisites: Go 1.22+, Node 20+ (tests only).

```powershell
go run .          # serves on :8080; prints the dashboard and LAN game URLs
```

- iPad (Safari): open the printed `http://<laptop-LAN-IP>:8080/` URL. Allow inbound connections in Windows Firewall if prompted.
- Laptop: open `http://localhost:8080/dashboard.html`. The dashboard and `/api/summary` only answer to loopback requests.
- Flags: `-addr`, `-data` (default `data`), `-config` (default `config.json`), `-web`.
- Storage: randomized reports only, in `data/reports.csv` (git-ignored). Delete or move it to reset; the server refuses a file written with a different config.
- Tests: `npm test` (Go unit/handler tests, JS rules/adapter/privacy tests, and an end-to-end test using a simulated game against the real server).
- Contract and mechanism details: [docs/CONTRACT.md](docs/CONTRACT.md). Targets and bands live only in [config.json](config.json).
- Evaluation (synthetic data only, seeded): `python -m venv .venv; .venv\Scripts\pip install -r analysis\requirements.txt`, then from `analysis/` run `..\.venv\Scripts\python test_ldp.py` and open or re-execute [analysis/evaluation.ipynb](analysis/evaluation.ipynb) (`..\.venv\Scripts\jupyter nbconvert --execute --to notebook --inplace evaluation.ipynb`).

## Problem and approach

Build a standalone, touch-friendly game that illustrates how a developer can estimate aggregate gameplay statistics without receiving the actual per-game outcomes. An iPad runs the game in Safari; a Windows laptop serves the app and displays estimates from locally randomized reports. The laptop and iPad can work together over a suitable network; no Mac or native iOS application is required.

The project is a plausible deployment with a reproducible simulation and analysis appropriate for an individual graduate-credit project. Keep the game itself simple; focus the additional effort on the privacy guarantee, the accuracy evaluation, and clear communication of limitations.

## Proposed implementation

- Use plain HTML, CSS, and JavaScript for the iPad game and laptop dashboard. Use a small Go HTTP server for static pages, report ingestion, local file storage, and summary queries. Use Python and a Jupyter notebook for reproducible simulation and analysis. Go and Python simplify the cross-platform demo and course writeup; a C++ application is not necessary.
- Define targets in a public game configuration as a list with a stable ID for each target; start with four entries. Derive the target count `N` from the list, and use the same list to render targets, run one timing opportunity per target in sequence, score each opportunity, randomize results, and label dashboard estimates. Do not hardcode the count in game or privacy logic. For each opportunity, a small, semi-transparent white glow grows from the target's center to its edge over 1.5 seconds; that instant is the ideal tap time. Award an integer score from 0 to 100 using linear decay from the ideal time: `round(100 * max(0, 1 - abs(tapTime - 1.5) / 1.5))`, where `tapTime` is seconds since that target's opportunity began. A tap at 1.5 seconds scores 100; taps at 0 or 3 seconds score 0. If there is no tap by 3 seconds, award 0 and advance; ignore later taps for that opportunity. The player sees a final game score equal to the average of the `N` target scores, rounded to an integer from 0 to 100.
- After all `N` opportunities, map each target score to its public score band, unary-encode and randomize each band's vector locally, and submit only the randomized values and public configuration/mechanism version and parameters. The report has one randomized score vector per configured target. Do not send exact scores, tap times, identifiers, or event timestamps. Do not log request bodies, addresses, or gameplay details in application logs. Explain participation and data handling before starting; do not submit abandoned games.
- Persist randomized reports in a local CSV file under the ignored `data` directory. Validate report schema, bounds, version, and declared parameters before accepting a record. Surface submission and file errors; do not silently claim a failed submission succeeded. Do not automatically retry uncertain submissions, which could duplicate a record.
- The laptop dashboard displays the count, estimated score-band distributions and average scores for each target, and an overall average derived from the target averages, alongside epsilon, uncertainty, and a small-sample warning. These are aggregate estimates, not decoded individual results. The dashboard's score summaries are approximate because the private reports use score bands. Refreshing the dashboard does not produce new reports or spend additional privacy budget.

## Modularity and game changes

- Separate the game UI and rules, an on-device outcome adapter, the privacy and submission logic, and the backend's validation, storage, and aggregation. The game and adapter produce the agreed outcome vector in memory; the privacy module randomizes it before the submission module can send a report. The backend must never depend on game rendering, input handling, or internal game state.
- Keep target definitions in one public configuration list with unique IDs. Derive the count from the list and iterate over it for rendering, gameplay, scoring, report encoding, validation, and dashboard labels; adding or removing targets should require changing the configuration, not duplicating or rewriting target-specific logic. Reject an empty list or duplicate IDs. Validate reports against the exact public configuration they declare.
- Define and document a versioned contract for the outcome fields and their meanings, allowed values, privacy parameters, and randomized report format. Changing the appearance, controls, or rules should only require changes to the game and, if necessary, its adapter, provided it still produces outcomes with the same contract and semantics.
- A different target configuration, set of metrics, value ranges, or meanings requires an explicit public configuration/contract version and review of privacy accounting, validation, storage, aggregation, dashboard labels, and evaluation. Do not mix reports from different configurations or mechanism parameters in the same estimates. Version information is public and must not be chosen based on private gameplay outcomes.
- Test the contract independently of a particular game, and verify that a replacement or simulated game adapter can submit valid outcomes through the same privacy and backend pipeline without backend changes. Keep this boundary simple rather than building a general-purpose plugin framework.

## Privacy design

- Privacy unit: one completed game and its `N` target scores. Default total epsilon is 2 per completed game, divided equally among the `N` target-score mechanisms, so `epsilon_target = 2 / N`. Sequential composition gives the game's `N` reported score distributions an overall epsilon of at most 2.
- Convert each integer target score to one of five public score bands: 0–20, 21–40, 41–60, 61–80, or 81–100. For each target, encode the band as a five-bit one-hot vector and independently perturb each bit. With `epsilon_target = 2 / N`, report 1 with probability `p = exp(epsilon_target/2) / (exp(epsilon_target/2) + 1)` for a true 1-bit, and with probability `q = 1 / (exp(epsilon_target/2) + 1)` for a true 0-bit. The unary mechanism has epsilon `log(p(1-q) / ((1-p)q)) = epsilon_target` for the whole vector. For band `i` and target `t`, estimate its count as `(sum_j B'_{j,t}[i] - n*q) / (p - q)`; divide by `n` for the estimated fraction. Estimate target means and the overall average from band midpoints, and label them as approximate because of banding and noise. Preserve raw estimates and explain that noise can produce negative counts or fractions outside [0, 1].
- Generate fresh independent randomness on the iPad with `crypto.getRandomValues`; fail explicitly if unavailable. Specify and test the actual sampling procedure and its finite-precision behavior. In the writeup distinguish the ideal mathematical guarantee from any implementation approximation.
- Keep an unmodified unbiased estimate for analysis. Sampling noise can make estimates negative, above 100%, or make category estimates fail to sum to 100%; the dashboard must not silently present those as exact probabilities. If a bounded visual is used, label it as clipped while preserving the original values and explain the resulting bias. Communicate uncertainty using a documented valid method under independent randomization, and distinguish mechanism uncertainty from representativeness of fair attendees.
- A second game from the same person spends additional privacy budget; this design does not establish a per-person lifetime guarantee or prevent repeat participation. Local DP protects the report contents, not a player's identity, presence, IP address, network metadata, or actions visible to bystanders. The iPad and the code it runs must be trusted to perform randomization before transmission. Network observers on HTTP can see and modify traffic and the served code; a controlled local network is a demo convenience, not authenticated encryption.
- With the default four targets and total epsilon 2, each five-bit unary mechanism uses epsilon 1/2 (so `p` is approximately 0.562 and `q` approximately 0.438). Increasing the configured target count lowers epsilon per target and increases report size; fair attendance alone may produce highly uncertain estimates. Make this limitation visible rather than promising useful precision for every metric.

## Network and demo setup

- Run the Go server on the Windows laptop and bind to the local network interface. Join both devices to the same network, then open the laptop's LAN address and server port in Safari on the iPad. Open the dashboard locally on the laptop. The laptop's `localhost` address is not the iPad's laptop address.
- Test the actual fair network early: public or campus Wi-Fi may isolate clients, Windows Firewall may block inbound connections, and Safari/iPadOS may request local-network access. Use a private hotspot or travel router as a backup if available and permitted; confirm that it allows device-to-device traffic. If networking fails, run the browser game and dashboard on the laptop to demonstrate the full workflow.
- For a controlled local-network prototype, plain HTTP permits local randomization but does not protect transport or code integrity. If stronger protection is needed, use authenticated HTTPS with a certificate trusted by the iPad and an appropriate deployment; avoid claiming an untrusted/self-signed warning provides that protection.
- Demonstrate a full fresh game, a successful randomized submission, dashboard refresh, and saved randomized record. If connectivity or disk writing fails, show a clear error rather than displaying a success.

## Evaluation and course deliverables

- Use seeded synthetic datasets with known score-band distributions and target means. Repeatedly simulate the `N` unary-encoded target-score mechanisms at multiple configured target counts, sample sizes, and total epsilon values, holding the privacy split explicit. Report bias, error or RMSE, uncertainty, and representative plots; include epsilon 2 and a fair-sized sample. Do not use or save actual fair participants' true outcomes as evaluation ground truth.
- Test that changing the public target list changes the number of game opportunities and report vectors without target-specific code changes. Test statistical estimates against known synthetic truth across repeated runs, including extreme score-band distributions. Explain that changing target count or epsilon changes the privacy/utility tradeoff and that splitting a game-level budget across `N` target reports reduces accuracy compared with spending it on one report.
- Prepare the required proposal, a reproducible 1–3 page writeup with mathematical mechanism and evaluation, a roughly five-minute demo/presentation video, and the implementation. Document any AI assistance. Deadlines (confirmed): the CS Fair is Friday, Dec 11, 2026; all other deliverables are due Monday, Dec 14, 2026.

## Implementation steps

1. Create the standalone Go/JavaScript project skeleton and document prerequisites, privacy scope, storage, and startup.
2. Define the versioned configurable target list and score/report contract, then implement the timing game, its adapter, and separate on-device randomization, including clear participation, no-tap advancement, and error behavior.
3. Implement the Go report endpoint, validation, CSV persistence, and aggregate estimation.
4. Build the dashboard with labeled estimates, uncertainty, privacy budget, and small-sample warnings.
5. Add focused contract, interchangeable-adapter, mechanism, validation, persistence, estimator, and end-to-end checks; test a real iPad-to-Windows connection when devices and networking are available.
6. Develop the reproducible Python notebook and prepare the course writeup and demo materials.

## Sources and considerations

- [Course project guidelines](https://jnear.github.io/cs3110-data-privacy/projects)
- [Programming Differential Privacy, Chapter 13: Local Differential Privacy](https://programming-dp.com/chapter13/)
- [MDN: Crypto.getRandomValues](https://developer.mozilla.org/en-US/docs/Web/API/Crypto/getRandomValues): supported in insecure contexts, unlike most of the Crypto interface.
- [Apple: local network access](https://support.apple.com/en-us/102229)
- [Randomized response and k-ary frequency estimation](https://metricgate.com/docs/local-differential-privacy-mechanism/)
- Before collecting fair data, check whether course or event consent, participant age, data retention, or institutional research policies impose additional requirements. Do not collect names or other unnecessary personal information.
