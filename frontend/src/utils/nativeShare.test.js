import { beforeEach, describe, expect, it, vi } from "vitest";

const { copyToClipboardMock, globalVarsMock } = vi.hoisted(() => ({
  copyToClipboardMock: vi.fn(() => Promise.resolve(true)),
  globalVarsMock: { publicShareHash: "" },
}));

vi.mock("@/api", () => ({
  resourcesApi: {
    getDownloadURL: vi.fn(() => "https://example.com/api/raw/report.xlsx"),
    getDownloadURLPublic: vi.fn(() => "https://example.com/api/public/dl/report.xlsx"),
  },
}));

vi.mock("@/utils/clipboard", () => ({
  copyToClipboard: copyToClipboardMock,
}));

vi.mock("@/utils/constants", () => ({
  globalVars: globalVarsMock,
}));

vi.mock("@/store", () => ({
  getters: {
    isShare: () => false,
  },
  state: {
    req: { source: "default" },
  },
}));

import { resourcesApi } from "@/api";
import { canNativeShare, nativeShareFile } from "./nativeShare.js";

function mockShare(implementation) {
  Object.defineProperty(window, "isSecureContext", {
    configurable: true,
    value: true,
  });
  navigator.share = vi.fn(implementation ?? (() => Promise.resolve()));
}

beforeEach(() => {
  copyToClipboardMock.mockClear();
  globalVarsMock.publicShareHash = "";
  vi.clearAllMocks();
  delete navigator.canShare;
  delete navigator.share;
  global.fetch = undefined;
});

describe("canNativeShare", () => {
  it("returns false when navigator.share is unavailable", () => {
    expect(canNativeShare()).toBe(false);
  });

  it("returns true when navigator.share exists and context is secure", () => {
    mockShare();
    expect(canNativeShare()).toBe(true);
  });
});

describe("nativeShareFile", () => {
  it("shares the download link directly without downloading the file first", async () => {
    mockShare();

    await nativeShareFile({ name: "report.xlsx", path: "/report.xlsx" });

    expect(global.fetch).toBeUndefined();
    expect(navigator.share).toHaveBeenCalledTimes(1);
    expect(navigator.share).toHaveBeenCalledWith({
      url: "https://example.com/api/raw/report.xlsx",
      title: "report.xlsx",
    });
    expect(copyToClipboardMock).not.toHaveBeenCalled();
  });

  it("copies the link to the clipboard when sharing is unsupported", async () => {
    await nativeShareFile({ name: "report.xlsx", path: "/report.xlsx" });

    expect(copyToClipboardMock).toHaveBeenCalledWith("https://example.com/api/raw/report.xlsx");
  });

  it("copies the link when the OS share sheet rejects with permission denied", async () => {
    mockShare(() => {
      const err = new Error("Permission denied");
      err.name = "NotAllowedError";
      return Promise.reject(err);
    });

    await nativeShareFile({ name: "report.xlsx", path: "/report.xlsx" });

    expect(copyToClipboardMock).toHaveBeenCalledWith("https://example.com/api/raw/report.xlsx");
  });

  it("uses the public share download URL on admin pages when publicShareHash is configured", async () => {
    globalVarsMock.publicShareHash = "pubhash";
    mockShare();

    await nativeShareFile({ name: "NekoBox.apk", path: "/软件下载/NekoBox.apk" });

    expect(resourcesApi.getDownloadURLPublic).toHaveBeenCalledWith(
      { hash: "pubhash" },
      ["/软件下载/NekoBox.apk"],
      false
    );
    expect(resourcesApi.getDownloadURL).not.toHaveBeenCalled();
    expect(navigator.share).toHaveBeenCalledWith({
      url: "https://example.com/api/public/dl/report.xlsx",
      title: "NekoBox.apk",
    });
  });

  it("silently ignores the user cancelling the OS share sheet", async () => {
    mockShare(() => {
      const err = new Error("cancelled");
      err.name = "AbortError";
      return Promise.reject(err);
    });

    await nativeShareFile({ name: "report.xlsx", path: "/report.xlsx" });

    expect(copyToClipboardMock).not.toHaveBeenCalled();
  });
});
