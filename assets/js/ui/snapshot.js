// Keeps one snapshot id per page for the publication or dataset it edits.
//
// The page renders <meta name="snapshot-id" content="..." data-record-url="...">.
// Every htmx request to that record gets the snapshot id as If-Match, and every
// response that carries X-Snapshot-ID (a successful update, or a fresh render of
// a tab) moves the page to the new snapshot id. Sections that were not
// re-rendered after an edit on the same page therefore don't cause false
// conflicts, while changes made elsewhere still do.

const SNAPSHOT_HEADER = "X-Snapshot-ID";

function snapshotMeta() {
  return document.querySelector('meta[name="snapshot-id"]');
}

function isRecordPath(meta, path) {
  if (!meta || !path) return false;
  const recordPath = new URL(meta.dataset.recordUrl, window.location.href)
    .pathname;
  const requestPath = new URL(path, window.location.href).pathname;
  return requestPath === recordPath || requestPath.startsWith(recordPath + "/");
}

// If-Match header for a request to path, if it concerns the page's record.
export function snapshotHeaders(path) {
  const meta = snapshotMeta();
  if (!isRecordPath(meta, path) || !meta.content) return {};
  return { "If-Match": meta.content };
}

// Take over the snapshot id from a response to a request to path.
export function updateSnapshot(path, xhr) {
  const meta = snapshotMeta();
  const snapshotID = xhr && xhr.getResponseHeader(SNAPSHOT_HEADER);
  if (snapshotID && isRecordPath(meta, path)) {
    meta.content = snapshotID;
  }
}

export default function () {
  document.body.addEventListener("htmx:configRequest", (evt) => {
    const headers = evt.detail.headers;
    // an element can still pass its own If-Match (e.g. the delete dialog)
    if (headers["If-Match"]) return;
    Object.assign(headers, snapshotHeaders(evt.detail.path));
  });

  document.body.addEventListener("htmx:afterRequest", (evt) => {
    updateSnapshot(evt.detail.pathInfo?.requestPath, evt.detail.xhr);
  });
}
