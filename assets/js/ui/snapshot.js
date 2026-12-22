// Keeps one snapshot id per page for the publication or dataset it edits.
//
// Dialogs are rendered when they open and carry the snapshot id they were
// rendered from in their own hx-headers. Elements that live on the page itself
// (delete buttons, sortable contributor tables, the file upload form) would
// hold on to the snapshot id of the moment their section was rendered, which is
// outdated after an edit in another section. Those are marked with
// data-if-match: they get the page's snapshot id as If-Match.
//
// The page renders <meta name="snapshot-id" content="..." data-record-url="...">
// and takes over the X-Snapshot-ID response header (a successful update, or a
// fresh render of a tab), unless the request was based on another snapshot id
// than the page's: a dialog opened after someone else changed the record must
// not make the rest of the page look up to date.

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

// If-Match header with the page's snapshot id for a request to path.
export function snapshotHeaders(path) {
  const meta = snapshotMeta();
  if (!isRecordPath(meta, path) || !meta.content) return {};
  return { "If-Match": meta.content };
}

// Take over the snapshot id from the response to a request to path that was
// sent with the given If-Match (if any).
export function updateSnapshot(path, ifMatch, xhr) {
  const meta = snapshotMeta();
  const snapshotID = xhr && xhr.getResponseHeader(SNAPSHOT_HEADER);
  if (!snapshotID || !isRecordPath(meta, path)) return;
  if (ifMatch && ifMatch !== meta.content) return;
  meta.content = snapshotID;
}

export default function () {
  document.body.addEventListener("htmx:configRequest", (evt) => {
    if (!evt.detail.elt.hasAttribute("data-if-match")) return;
    Object.assign(evt.detail.headers, snapshotHeaders(evt.detail.path));
  });

  document.body.addEventListener("htmx:afterRequest", (evt) => {
    const config = evt.detail.requestConfig;
    updateSnapshot(
      evt.detail.pathInfo?.requestPath,
      config?.headers?.["If-Match"],
      evt.detail.xhr,
    );
  });
}
