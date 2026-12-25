package views

// Class lists shared by several components. Tailwind scans the Go and .templ
// files in this directory for class names; see styles/app.css.
const (
	focusClass = "focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ink"

	inputClass = "w-full rounded-md border border-line bg-ground px-3 py-2 text-base font-normal text-ink " +
		"placeholder:text-soft focus-visible:border-ink focus-visible:outline-1 focus-visible:outline-ink " +
		"aria-invalid:border-danger sm:text-sm"

	buttonClass = "inline-flex h-10 cursor-pointer items-center justify-center rounded-md px-4 text-sm font-semibold " +
		"whitespace-nowrap transition-colors disabled:cursor-wait disabled:opacity-50 " + focusClass
	primaryClass = "bg-ink text-ground hover:bg-ink/85"
	quietClass   = "text-ink hover:bg-ink/8"
	dangerClass  = "text-danger hover:bg-danger/10"
)
