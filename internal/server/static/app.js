// Small UI helpers for bandapp. Everything else is htmx.
(() => {
  // Reorder / remove band rows in the event form.
  document.addEventListener("click", (e) => {
    const btn = e.target.closest("[data-move]");
    if (btn) {
      const row = btn.closest("li");
      switch (btn.dataset.move) {
        case "up":
          row.previousElementSibling?.before(row);
          break;
        case "down":
          row.nextElementSibling?.after(row);
          break;
        case "remove":
          row.remove();
          break;
      }
      return;
    }

    // Dismiss the error toast.
    if (e.target.closest("[data-dismiss]")) {
      document.getElementById("toast").replaceChildren();
    }
  });
})();
