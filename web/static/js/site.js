// Site interactions for the Grace Chapel brochure draft.
// All form submissions and media actions are simulated in the browser;
// nothing is sent to a server.
(function () {
  "use strict";

  var modal = document.getElementById("site-modal");
  var modalTitle = document.getElementById("modal-title");
  var modalBody = document.getElementById("modal-body");
  var navToggle = document.querySelector("[data-nav-toggle]");
  var primaryNav = document.getElementById("primary-nav");
  var toastTimer = null;

  function openModal(title, bodyNode) {
    if (!modal) return;
    modalTitle.textContent = title;
    modalBody.replaceChildren(bodyNode);
    modal.hidden = false;
    document.body.classList.add("modal-open");
    var focusable = modal.querySelector("input, textarea, select, button");
    if (focusable) focusable.focus();
  }

  function closeModal() {
    if (!modal) return;
    modal.hidden = true;
    document.body.classList.remove("modal-open");
  }

  function openMessageModal(title, message) {
    var p = document.createElement("p");
    p.textContent = message;
    openModal(title, p);
  }

  function showToast(message) {
    var toast = document.querySelector(".toast");
    if (!toast) {
      toast = document.createElement("div");
      toast.className = "toast";
      toast.setAttribute("role", "status");
      document.body.appendChild(toast);
    }
    toast.textContent = message;
    toast.classList.add("toast-visible");
    clearTimeout(toastTimer);
    toastTimer = setTimeout(function () {
      toast.classList.remove("toast-visible");
    }, 3200);
  }

  // Mobile navigation
  if (navToggle && primaryNav) {
    navToggle.addEventListener("click", function () {
      var expanded = navToggle.getAttribute("aria-expanded") === "true";
      navToggle.setAttribute("aria-expanded", String(!expanded));
      primaryNav.classList.toggle("nav-open", !expanded);
    });
  }

  // Modal close controls + Escape key
  document.addEventListener("click", function (event) {
    if (event.target.closest("[data-modal-close]")) {
      closeModal();
    }
  });

  document.addEventListener("keydown", function (event) {
    if (event.key === "Escape" && modal && !modal.hidden) {
      closeModal();
    }
  });

  // Prayer request modal (form lives in a <template> in base.html)
  var prayerTemplate = document.getElementById("prayer-form-template");
  document.querySelectorAll("[data-prayer-open]").forEach(function (button) {
    button.addEventListener("click", function () {
      if (!prayerTemplate) return;
      openModal("Send a prayer request", prayerTemplate.content.cloneNode(true));
    });
  });

  // Sermon "watch" buttons
  document.querySelectorAll("[data-sermon]").forEach(function (button) {
    button.addEventListener("click", function () {
      var title = button.getAttribute("data-sermon");
      openMessageModal(
        title,
        "Video placeholder. In the live site this would play the message right here."
      );
    });
  });

  // Event "add to calendar" buttons
  document.querySelectorAll("[data-event]").forEach(function (button) {
    button.addEventListener("click", function () {
      var name = button.getAttribute("data-event");
      showToast("Added \u201C" + name + "\u201D to your calendar (simulated)");
    });
  });

  // Simulated forms: validate, fake a request, show the success message.
  document.addEventListener("submit", function (event) {
    var form = event.target.closest("[data-simulated-form]");
    if (!form) return;

    event.preventDefault();
    if (!form.checkValidity()) {
      form.reportValidity();
      return;
    }

    var submitButton = form.querySelector('button[type="submit"]');
    var originalLabel = submitButton ? submitButton.textContent : "";
    if (submitButton) {
      submitButton.disabled = true;
      submitButton.textContent = "Sending\u2026";
    }

    setTimeout(function () {
      var title = form.getAttribute("data-success-title") || "Thank you";
      var body =
        form.getAttribute("data-success-body") ||
        "This is a draft site, so nothing was sent.";
      form.reset();
      if (submitButton) {
        submitButton.disabled = false;
        submitButton.textContent = originalLabel;
      }
      openMessageModal(title, body);
    }, 700);
  });
})();
