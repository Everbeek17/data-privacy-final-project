# CS Fair project: locally private game analytics

This repository currently contains a project plan; the game and dashboard have not been implemented yet.

## Problem and approach

Build a standalone, touch-friendly game that illustrates how a developer can estimate aggregate gameplay statistics without receiving the actual per-game outcomes. An iPad runs the game in Safari; a Windows laptop serves the app and displays estimates from locally randomized reports. The laptop and iPad can work together over a suitable network; no Mac or native iOS application is required.

The project is a plausible deployment with a reproducible simulation and analysis appropriate for an individual graduate-credit project. Keep the game itself simple; focus the additional effort on the privacy guarantee, the accuracy evaluation, and clear communication of limitations.

## Proposed implementation

- Use plain HTML, CSS, and JavaScript for the iPad game and laptop dashboard. Use a small Go HTTP server for static pages, report ingestion, local file storage, and summary queries. Use Python and a Jupyter notebook for reproducible simulation and analysis. Go and Python simplify the cross-platform demo and course writeup; a C++ application is not necessary.
- As the initial game, show four always-available targets. A run ends when all four are hit or after 45 seconds. Record a fixed vector on the iPad: four target-hit bits, one all-targets-hit success bit, and one elapsed-time category. The three time categories are 0–15 seconds, over 15–30 seconds, and over 30 seconds or timeout. Even if a player times out, each target has a defined hit/miss value.
- Only after the game completes, randomize all six fields locally. Send one fixed-shape report containing only randomized values and the public mechanism version and parameters. Do not send true outcomes, raw timing, identifiers, or precise event timestamps. Do not log request bodies, addresses, or gameplay details in application logs. Explain participation and data handling before starting; do not submit abandoned games.
- Persist randomized reports in a local CSV file under the ignored `data` directory. Validate report schema, bounds, version, and declared parameters before accepting a record. Surface submission and file errors; do not silently claim a failed submission succeeded. Do not automatically retry uncertain submissions, which could duplicate a record.
- The laptop dashboard displays the count, estimated success and target-hit rates, and estimated time-category distribution, alongside epsilon, uncertainty, and a small-sample warning. These are aggregate estimates, not decoded individual results. Refreshing the dashboard does not produce new reports or spend additional privacy budget.

## Modularity and game changes

- Separate the game UI and rules, an on-device outcome adapter, the privacy and submission logic, and the backend's validation, storage, and aggregation. The game and adapter produce the agreed outcome vector in memory; the privacy module randomizes it before the submission module can send a report. The backend must never depend on game rendering, input handling, or internal game state.
- Define and document a versioned contract for the outcome fields and their meanings, allowed values, privacy parameters, and randomized report format. Changing the appearance, controls, or rules should only require changes to the game and, if necessary, its adapter, provided it still produces outcomes with the same contract and semantics.
- A different set of metrics, value ranges, or meanings requires an explicit contract version and review of privacy accounting, validation, storage, aggregation, dashboard labels, and evaluation. Do not mix reports with different meanings or mechanism parameters in the same estimates. Version information is public and must not be chosen based on private gameplay outcomes.
- Test the contract independently of a particular game, and verify that a replacement or simulated game adapter can submit valid outcomes through the same privacy and backend pipeline without backend changes. Keep this boundary simple rather than building a general-purpose plugin framework.

## Privacy design

- Privacy unit: one completed game and its entire six-field outcome vector. Default total epsilon is 2 per completed game, split equally into six mechanisms, each with epsilon 1/3. Sequential composition gives the vector an overall epsilon of at most 2, even though its fields are correlated.
- For each of the five binary fields, independently use randomized response: return the true bit with probability `p = exp(1/3) / (exp(1/3) + 1)` and its complement with probability `q = 1 - p`. Estimate the true fraction from randomized fraction `r` as `(r - q) / (p - q)`.
- For the three time categories, use 3-ary randomized response: report the true category with probability `p = exp(1/3) / (exp(1/3) + 2)` and each other category with probability `q = 1 / (exp(1/3) + 2)`. Estimate each category's fraction using the same inversion `(r - q) / (p - q)`.
- Generate fresh independent randomness on the iPad with `crypto.getRandomValues`; fail explicitly if unavailable. Specify and test the actual sampling procedure and its finite-precision behavior. In the writeup distinguish the ideal mathematical guarantee from any implementation approximation.
- Keep an unmodified unbiased estimate for analysis. Sampling noise can make estimates negative, above 100%, or make category estimates fail to sum to 100%; the dashboard must not silently present those as exact probabilities. If a bounded visual is used, label it as clipped while preserving the original values and explain the resulting bias. Communicate uncertainty using a documented valid method under independent randomization, and distinguish mechanism uncertainty from representativeness of fair attendees.
- A second game from the same person spends additional privacy budget; this design does not establish a per-person lifetime guarantee or prevent repeat participation. Local DP protects the report contents, not a player's identity, presence, IP address, network metadata, or actions visible to bystanders. The iPad and the code it runs must be trusted to perform randomization before transmission. Network observers on HTTP can see and modify traffic and the served code; a controlled local network is a demo convenience, not authenticated encryption.
- At epsilon 2 split six ways, the binary truthful-report probability is approximately 0.583. Fair attendance alone may produce highly uncertain estimates. Make this limitation visible rather than promising useful precision for every metric.

## Network and demo setup

- Run the Go server on the Windows laptop and bind to the local network interface. Join both devices to the same network, then open the laptop's LAN address and server port in Safari on the iPad. Open the dashboard locally on the laptop. The laptop's `localhost` address is not the iPad's laptop address.
- Test the actual fair network early: public or campus Wi-Fi may isolate clients, Windows Firewall may block inbound connections, and Safari/iPadOS may request local-network access. Use a private hotspot or travel router as a backup if available and permitted; confirm that it allows device-to-device traffic. If networking fails, run the browser game and dashboard on the laptop to demonstrate the full workflow.
- For a controlled local-network prototype, plain HTTP permits local randomization but does not protect transport or code integrity. If stronger protection is needed, use authenticated HTTPS with a certificate trusted by the iPad and an appropriate deployment; avoid claiming an untrusted/self-signed warning provides that protection.
- Demonstrate a full fresh game, a successful randomized submission, dashboard refresh, and saved randomized record. If connectivity or disk writing fails, show a clear error rather than displaying a success.

## Evaluation and course deliverables

- Use seeded synthetic datasets with known success, target, and timing distributions. Repeatedly simulate the same six-field mechanisms at multiple sample sizes and total epsilon values, holding the privacy split explicit. Report bias, error or RMSE, uncertainty, and representative plots; include epsilon 2 and a fair-sized sample. Do not use or save actual fair participants' true outcomes as evaluation ground truth.
- Test statistical estimates against known synthetic truth across repeated runs, including extreme category distributions. Explain that changing epsilon changes the privacy/utility tradeoff and that six simultaneous reports are much less accurate than a single report with the same total budget.
- Prepare the required proposal, a reproducible 1–3 page writeup with mathematical mechanism and evaluation, a roughly five-minute demo/presentation video, and the implementation. Document any AI assistance. The course page labels itself Fall 2026 but lists 2025 due dates, so verify current deadlines with the instructor rather than assuming either date is correct.

## Implementation steps

1. Create the standalone Go/JavaScript project skeleton and document prerequisites, privacy scope, storage, and startup.
2. Define the versioned outcome and report contract, then implement the initial touch game, its adapter, and separate on-device randomization, including clear participation, timeout, and error behavior.
3. Implement the Go report endpoint, validation, CSV persistence, and aggregate estimation.
4. Build the dashboard with labeled estimates, uncertainty, privacy budget, and small-sample warnings.
5. Add focused contract, interchangeable-adapter, mechanism, validation, persistence, estimator, and end-to-end checks; test a real iPad-to-Windows connection when devices and networking are available.
6. Develop the reproducible Python notebook and prepare the course writeup and demo materials.

## Sources and considerations

- [Course project guidelines](https://jnear.github.io/cs3110-data-privacy/projects)
- [MDN: Crypto.getRandomValues](https://developer.mozilla.org/en-US/docs/Web/API/Crypto/getRandomValues): supported in insecure contexts, unlike most of the Crypto interface.
- [Apple: local network access](https://support.apple.com/en-us/102229)
- [Randomized response and k-ary frequency estimation](https://metricgate.com/docs/local-differential-privacy-mechanism/)
- Before collecting fair data, check whether course or event consent, participant age, data retention, or institutional research policies impose additional requirements. Do not collect names or other unnecessary personal information.
