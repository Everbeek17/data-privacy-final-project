// Submission: sends an already-randomized report. Never retries automatically
// (a retry after an uncertain failure could duplicate a record).
export async function submitReport(report) {
  const res = await fetch("/api/report", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(report),
  });
  if (!res.ok) throw new Error(`server rejected the report (${res.status})`);
}
