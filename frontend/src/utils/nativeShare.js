import { resourcesApi } from "@/api/index.js";
import { getters, state } from "@/store/index.ts";
import { copyToClipboard } from "@/utils/clipboard.js";
import { globalVars } from "@/utils/constants.js";

export function canNativeShare() {
  return (
    typeof navigator !== "undefined" &&
    typeof navigator.share === "function" &&
    window.isSecureContext
  );
}

function buildDownloadUrl(item) {
  if (getters.isShare()) {
    return resourcesApi.getDownloadURLPublic(state.shareInfo, [item.path], false);
  }
  // On admin pages, use the configured public share hash when available so the
  // shared link works for recipients (e.g. opened on a phone) without an admin token.
  const publicShareHash = globalVars?.publicShareHash;
  if (publicShareHash) {
    return resourcesApi.getDownloadURLPublic({ hash: publicShareHash }, [item.path], false);
  }
  const source = item.source || state.req?.source;
  return resourcesApi.getDownloadURL(source, item.path, false, false);
}

/**
 * Share a file download link via the OS/browser share sheet.
 * The share call happens synchronously inside the click gesture (no download/fetch first),
 * otherwise browsers reject with "Permission denied". If the share sheet is unavailable
 * or rejected, the link is copied to the clipboard so it can still be pasted into any app.
 */
export async function nativeShareFile(item) {
  const filename = item.name || item.path?.split("/").pop() || "file";
  const url = buildDownloadUrl(item);

  if (canNativeShare()) {
    try {
      await navigator.share({ url, title: filename });
      return;
    } catch (e) {
      if (e?.name === "AbortError") {
        return;
      }
      // Fall back to copying the link when the OS share sheet is unavailable/denied.
    }
  }
  await copyToClipboard(url);
}
