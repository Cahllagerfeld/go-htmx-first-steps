// htmx loads content; this opens and closes the dialog and the error message.
const dialog = () => document.getElementById("dialog");
const flash = () => document.getElementById("flash");

function showFlash() {
	// While a modal dialog is open, everything outside of it can't be clicked.
	(dialog().open ? dialog() : document.body).append(flash());
	flash().showPopover();
}

document.addEventListener("htmx:after:swap", () => {
	if (document.getElementById("dialog-content").childElementCount && !dialog().open) {
		dialog().showModal();
	}
	if (flash().childElementCount) showFlash();
});

// Sent by the server after a book was added, changed or deleted.
document.addEventListener("booksChanged", () => {
	dialog().close();
	flash().hidePopover();
});

// The request got no response at all.
document.addEventListener("htmx:error", () => {
	flash().replaceChildren(document.getElementById("offline-message").content.cloneNode(true));
	showFlash();
});

// These events don't bubble, so they are caught on the way down.
document.addEventListener("close", (event) => {
	if (event.target === dialog()) document.getElementById("dialog-content").replaceChildren();
}, true);
document.addEventListener("toggle", (event) => {
	if (event.target === flash() && event.newState === "closed") flash().replaceChildren();
}, true);
