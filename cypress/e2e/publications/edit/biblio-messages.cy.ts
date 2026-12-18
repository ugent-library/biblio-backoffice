import { testFormAccessibility } from "support/util";

describe("Editing publication Biblio messages", () => {
  describe("as researcher", () => {
    beforeEach(() => {
      cy.loginAsResearcher("researcher1");

      cy.setUpPublication();
      cy.visitPublication();

      cy.contains(".nav .nav-item", "Biblio Messages").click();
    });

    it("should be possible to add and edit Biblio message", () => {
      cy.contains(".card", "Messages from and for Biblio team")
        .contains(".btn", "Edit")
        .click();

      cy.ensureModal("Edit messages from and for Biblio team")
        .within(() => {
          cy.setFieldByLabel("Message", "initial message");
        })
        .closeModal(true);
      cy.ensureNoModal();

      cy.get("#message-body").should("contain", "initial message");

      cy.contains(".card", "Messages from and for Biblio team")
        .contains(".btn", "Edit")
        .click();

      cy.ensureModal("Edit messages from and for Biblio team")
        .within(() => {
          cy.setFieldByLabel("Message", "updated message");
        })
        .closeModal(true);
      cy.ensureNoModal();

      cy.get("#message-body").should("contain", "updated message");
    });

    it("should have clickable labels in the edit Biblio message dialog", () => {
      cy.updateFields("Messages from and for Biblio team", () => {
        testFormAccessibility(
          {
            "textarea[name=message]": "Message",
          },
          "Message",
        );
      });
    });

    it("should be possible to clear the Biblio message", () => {
      cy.updateFields(
        "Messages from and for Biblio team",
        () => {
          cy.setFieldByLabel("Message", "message to clear");
        },
        true,
      );

      cy.get("#message-body").should("contain", "message to clear");

      cy.contains(".card", "Messages from and for Biblio team")
        .contains(".btn", "Clear")
        .click();

      cy.ensureNoModal();
      cy.get("#message-body").should("not.contain", "message to clear");
    });
  });

  describe("as librarian", () => {
    beforeEach(() => {
      cy.loginAsLibrarian("librarian1");

      cy.setUpPublication();
      cy.visitPublication();

      cy.contains(".nav .nav-item", "Biblio Messages").click();
    });

    it("should be possible to add and edit librarian tags", () => {
      cy.contains(".card", "Librarian tags").contains(".btn", "Edit").click();

      cy.ensureModal(/^Edit Librarian tags/)
        .within(() => {
          cy.setFieldByLabel(
            "Librarian tags",
            "initial tag 1{enter}initial tag 2{enter}initial tag 3{enter}",
          );

          // Give Tagify a bit of time to process this
          cy.wait(50);
        })
        .closeModal(true);
      cy.ensureNoModal();

      cy.get("#reviewer-tags-body .badge")
        .map("textContent")
        .should("have.ordered.members", [
          "initial tag 1",
          "initial tag 2",
          "initial tag 3",
        ]);

      cy.contains(".card", "Librarian tags").contains(".btn", "Edit").click();

      cy.ensureModal(/^Edit Librarian tags/)
        .within(() => {
          cy.setFieldByLabel("Librarian tags", "updated tag 4{enter}");

          cy.contains("tags tag", "initial tag 2").find("x").click();

          cy.setFieldByLabel("Librarian tags", "updated tag 5{enter}");

          // Give Tagify a bit of time to process this
          cy.wait(50);
        })
        .closeModal(true);
      cy.ensureNoModal();

      cy.get("#reviewer-tags-body .badge")
        .map("textContent")
        .should("have.ordered.members", [
          "initial tag 1",
          "initial tag 3",
          "updated tag 4",
          "updated tag 5",
        ]);
    });

    it("should have clickable labels in the edit librarian tags dialog", () => {
      cy.updateFields("Librarian tags", () => {
        testFormAccessibility(
          {
            ".tags:has(textarea#reviewer_tags) tags span.tagify__input[contenteditable]":
              "Librarian tags",
          },
          "Librarian tags",
          ["textarea[data-input-name=reviewer_tags]"],
        );
      });
    });

    it("should be possible to add and edit librarian notes", () => {
      cy.contains(".card", "Librarian note").contains(".btn", "Edit").click();

      cy.ensureModal(/^Edit Librarian note/)
        .within(() => {
          cy.setFieldByLabel("Librarian note", "initial note");
        })
        .closeModal(true);
      cy.ensureNoModal();

      cy.get("#reviewer-note-body").should("contain", "initial note");

      cy.contains(".card", "Librarian note").contains(".btn", "Edit").click();

      cy.ensureModal(/^Edit Librarian note/)
        .within(() => {
          cy.setFieldByLabel("Librarian note", "updated note");
        })
        .closeModal(true);
      cy.ensureNoModal();

      cy.get("#reviewer-note-body").should("contain", "updated note");
    });

    it("should have clickable labels in the edit librarian note dialog", () => {
      cy.updateFields("Librarian note", () => {
        testFormAccessibility(
          {
            "textarea[name=reviewer_note]": "Librarian note",
          },
          "Librarian note",
        );
      });
    });

    it("should be possible to clear librarian tags and notes", () => {
      cy.updateFields(
        "Librarian tags",
        () => {
          cy.setFieldByLabel("Librarian tags", "tag to clear{enter}");

          // Give Tagify a bit of time to process this
          cy.wait(50);
        },
        true,
      );

      cy.contains(".card", "Librarian tags").contains(".btn", "Clear").click();

      cy.ensureNoModal();
      cy.get("#reviewer-tags-body .badge").should("not.exist");

      cy.updateFields(
        "Librarian note",
        () => {
          cy.setFieldByLabel("Librarian note", "note to clear");
        },
        true,
      );

      cy.contains(".card", "Librarian note").contains(".btn", "Clear").click();

      cy.ensureNoModal();
      cy.get("#reviewer-note-body").should("not.contain", "note to clear");
    });
  });
});
