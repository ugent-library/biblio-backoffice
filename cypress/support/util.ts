const NO_LOG = { log: false };
const ACTUAL_FIELDS_SELECTOR =
  "input:not([type=hidden], [type=submit], [type=reset], [type=button], [type=image]), textarea, select";

export function getRandomText() {
  return crypto.randomUUID().replace(/-/g, "").toUpperCase();
}

export function testFormAccessibility(
  form: Record<string, string | RegExp>,
  autoFocusLabel?: string,
  ignoredFields: string[] = [],
) {
  testFocusForLabels(ignoredFields, form, autoFocusLabel);

  testAriaDescriptionAttributes();
}

function testFocusForLabels(
  ignoredFields: string[],
  form: Record<string, string | RegExp>,
  autoFocusLabel: string,
) {
  cy.get<HTMLFormElement>(ACTUAL_FIELDS_SELECTOR, NO_LOG).then(
    (allFormFields) => {
      ignoredFields.forEach((f) => (allFormFields = allFormFields.not(f)));

      for (const selector of Object.keys(form)) {
        testFocusForLabel(
          form[selector],
          selector,
          autoFocusLabel === form[selector],
        );

        allFormFields = allFormFields.not(selector);
      }

      expect(allFormFields.length).to.eq(
        0,
        "Not all fields were checked: " +
          allFormFields
            .get()
            .map((f) => `${f.tagName.toLowerCase()}[name=${f.name}]`)
            .join(", "),
      );
    },
  );
}

function testAriaDescriptionAttributes() {
  cy.root(NO_LOG).then(($context) => {
    // Add 2 extra fields for each repeated form value
    $context.find("button.form-value-add").trigger("click");
    $context.find("button.form-value-add").trigger("click");

    // .form-text elements close to a field (within the same parent) are considered crucial information for accessibility
    $context.find(".form-text").each((_, formText) => {
      const $fields = Cypress.$(formText).parent().find(ACTUAL_FIELDS_SELECTOR);
      expect($fields).to.have.length.above(0);

      $fields.each((_, field) => {
        expect(field).to.satisfy(
          // These fields should either have an aria-describedby attribute or aria-description combined with aria-details attributes.
          (f: HTMLFormElement) => {
            return (
              // aria-describedby references id attribute of .form-text element
              f.getAttribute("aria-describedby") === formText.id ||
              // aria-description contains the same text content as .form-text element
              (checkAriaDescription(f, formText) &&
                // aria-details references id attribute of .form-text element
                f.getAttribute("aria-details") === formText.id)
            );
          },
          "Field is missing accessibility information referencing its .form-text node.",
        );
      });
    });
  });
}

function checkAriaDescription(field: HTMLFormElement, formText: HTMLElement) {
  const ariaDescription = field.getAttribute("aria-description");

  if (ariaDescription) {
    // We check that the word sequence from the .form-text element is contained in the aria-description (ignoring any other information)
    const words = formText.innerText.split(/[^a-zA-Z0-9]+/g).filter(Boolean);
    const regex = new RegExp(`^.*${words.join(".*")}.*$`, "s");

    return regex.test(ariaDescription);
  }

  return false;
}

function testFocusForLabel(
  labelText: string | RegExp,
  fieldSelector: string,
  autoFocus = false,
) {
  cy.getLabel(labelText)
    .as("theLabel")
    .then(($label) => {
      if ($label.length !== 1) {
        expect($label).to.have.lengthOf(1);
      }
    })
    .parent(NO_LOG)
    .find(fieldSelector, NO_LOG)
    .then(($field) => {
      if ($field.length !== 1) {
        expect($field).to.have.lengthOf(1);
      }
    })
    .first(NO_LOG)
    .as("theField")
    .should(autoFocus ? "be.focused" : "not.be.focused");

  if (autoFocus) {
    cy.focused(NO_LOG).blur();
    cy.get("@theField", NO_LOG).should("not.be.focused");
  }

  cy.get("@theLabel", NO_LOG).click();
  cy.get("@theField", NO_LOG).should("be.focused");
}

export function getCSRFToken() {
  return cy.state("ctx").CSRFToken;
}

export function extractHtmxJsonAttribute<T extends object>(
  response: Cypress.Response<string>,
  selector: string,
  hxAttributeName: `hx-${string}`,
): T {
  const $partial = Cypress.$(response.body);
  const $node = $partial.find(selector);

  if ($node.length === 0) {
    return null;
  }

  const hxAttribute = $node.attr(hxAttributeName);
  return JSON.parse(decodeEntities(hxAttribute)) as T;
}

// The record pages send their current snapshot ID in the X-Snapshot-ID header
export function getSnapshotId(
  scope: Biblio.Scope,
  biblioId: string,
): Cypress.Chainable<string> {
  return cy
    .request({ url: `/${scope}/${biblioId}`, log: false })
    .then((response) => {
      const snapshotId = response.headers["x-snapshot-id"];
      if (!snapshotId) {
        throw new Error(`No snapshot ID found for ${scope} ${biblioId}`);
      }

      return snapshotId as string;
    });
}

function decodeEntities(encodedString: string) {
  var textArea = document.createElement("textarea");

  textArea.innerHTML = encodedString;

  return textArea.value;
}

export function waitForIndex(scope: Biblio.Scope, biblioId: string) {
  let count = 0;

  const doCheckIndex = () => {
    count++;

    const url = new URL(
      `/biblio_${scope}s/_search`,
      Cypress.env("ELASTICSEARCH_ORIGIN"),
    ).toString();

    cy.request({
      url,
      qs: {
        size: 0,
        q: `_id:${biblioId}`,
      },
      ...NO_LOG,
    }).then((r) => {
      if (r.body.hits.total < 1) {
        if (count < 20) {
          cy.wait(100, NO_LOG).then(doCheckIndex);
        } else {
          throw new Error("Timed out waiting for index to be ready");
        }
      }
    });
  };

  doCheckIndex();
}
