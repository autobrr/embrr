import { useEffect, useState } from "react";

import { baseMime, type EnvelopeFile } from "@lib/secret";

// Only raster formats a browser decodes as nothing but pixels get a preview. SVG can carry script
// and HTML is a page, so they and every other type are download only.
const PREVIEW_TYPES = new Set(["image/png", "image/jpeg", "image/gif", "image/webp"]);

export interface FileURLs {
  download: string;
  // preview is set for an image the page may show, and pdf for a PDF it may open in a new tab.
  preview?: string;
  pdf?: string;
}

// useFileURLs makes the object URLs of a decrypted file and revokes them when the file goes. It is
// null until they exist.
export const useFileURLs = (file: EnvelopeFile): FileURLs | null => {
  const [urls, setUrls] = useState<FileURLs | null>(null);
  const type = baseMime(file.mime);

  useEffect(() => {
    // The download is typed as bytes, so the browser saves it and never renders it.
    const next: FileURLs = { download: URL.createObjectURL(new Blob([file.data as Uint8Array<ArrayBuffer>], { type: "application/octet-stream" })) };

    if (PREVIEW_TYPES.has(type)) {
      next.preview = URL.createObjectURL(new Blob([file.data as Uint8Array<ArrayBuffer>], { type }));
    }

    if (type === "application/pdf") {
      next.pdf = URL.createObjectURL(new Blob([file.data as Uint8Array<ArrayBuffer>], { type }));
    }

    setUrls(next);

    return () => {
      Object.values(next).forEach((url) => URL.revokeObjectURL(url));
    };
  }, [file, type]);

  return urls;
};
