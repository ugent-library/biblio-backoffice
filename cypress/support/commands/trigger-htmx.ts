import { logCommand } from "./helpers";

const NO_LOG = { log: false };

const METHODS = {
  "hx-get": "GET",
  "hx-post": "POST",
  "hx-put": "PUT",
  "hx-delete": "DELETE",
} as const;

type HtmxMethod = keyof typeof METHODS;

export default function triggerHtmx(
  subject: JQuery<HTMLElement>,
  method: HtmxMethod,
): Cypress.Chainable<Cypress.Response<string>> {
  const url = subject.attr(method);
  if (!url) {
    throw new Error(`Could not find '${method}' attribute on subject`);
  }

  const hxHeaders = JSON.parse(subject.attr(`hx-headers`) ?? "null") ?? {};

  // Like assets/js/ui/snapshot.js: elements marked with data-if-match get the
  // page's snapshot ID. The page itself is not updated, so this acts like a
  // change made in another session.
  if (subject.is("[data-if-match]")) {
    const snapshotId = subject[0].ownerDocument
      .querySelector('meta[name="snapshot-id"]')
      ?.getAttribute("content");

    if (snapshotId) {
      hxHeaders["If-Match"] = snapshotId;
    }
  }

  const log = logCommand(
    "triggerHtmx",
    { method, url, "hx-headers": hxHeaders },
    method,
  );

  return cy
    .htmxRequest({
      url,
      method: METHODS[method],
      headers: {
        ...hxHeaders,
      },
      ...NO_LOG,
    })
    .finishLog(log);
}

declare global {
  namespace Cypress {
    interface Chainable {
      triggerHtmx(method: HtmxMethod): Chainable<Response<string>>;
    }
  }
}
