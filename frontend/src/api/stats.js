import { getApiPath } from "@/utils/url.js";
import { fetchJSON, fetchURL } from "./utils.ts";

export function getOverview(days = 30) {
  return fetchJSON(getApiPath("stats/overview", { days }));
}

export function listVisits(params = {}) {
  return fetchJSON(getApiPath("stats/visits", params));
}

export async function downloadExport(params = {}) {
  const url = getApiPath("stats/export", params);
  const res = await fetchURL(url);
  const blob = await res.blob();
  let filename = "visit-stats.csv";
  const disposition = res.headers.get("Content-Disposition") || "";
  const match = disposition.match(/filename="?([^";]+)"?/i);
  if (match?.[1]) {
    filename = match[1];
  }
  const objectUrl = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = objectUrl;
  link.download = filename;
  document.body.appendChild(link);
  link.click();
  document.body.removeChild(link);
  setTimeout(() => URL.revokeObjectURL(objectUrl), 1000);
}
