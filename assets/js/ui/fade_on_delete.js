// Fade out a row before its delete request is sent.
export default function () {
  document.body.addEventListener("htmx:confirm", (evt) => {
    if (evt.detail.verb !== "delete") return;
    const row = evt.detail.elt.closest("tr, .list-group-item");
    if (!row) return;

    evt.preventDefault();
    row.classList.add("is-removing");
    setTimeout(() => evt.detail.issueRequest(true), 400);
  });

  // still there after the request: the delete failed
  document.body.addEventListener("htmx:afterRequest", (evt) => {
    evt.target.closest(".is-removing")?.classList.remove("is-removing");
  });
}
