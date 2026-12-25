package views

// Class lists shared by several components. Tailwind scans this file and the
// .templ files for class names; see styles/app.css.
const (
	cardClass = "rounded-xl border border-zinc-200 bg-white shadow-xs dark:border-zinc-800 dark:bg-zinc-900"

	inputClass = "h-9 w-full rounded-md border border-zinc-300 bg-white px-3 text-sm placeholder:text-zinc-400 " +
		"focus-visible:outline-2 focus-visible:outline-emerald-600 aria-invalid:border-red-500 " +
		"dark:border-zinc-700 dark:bg-zinc-950 dark:placeholder:text-zinc-600"

	buttonClass = "inline-flex h-9 cursor-pointer items-center rounded-md px-3 text-sm font-medium whitespace-nowrap " +
		"focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-emerald-600 " +
		"disabled:cursor-wait disabled:opacity-50"
	primaryClass = "bg-emerald-700 text-white hover:bg-emerald-800"
	quietClass   = "text-zinc-700 hover:bg-zinc-100 dark:text-zinc-300 dark:hover:bg-zinc-800"
	dangerClass  = "text-red-700 hover:bg-red-50 dark:text-red-400 dark:hover:bg-red-950"

	mutedClass = "text-sm text-zinc-500 dark:text-zinc-400"
)
