package shortener

import (
	. "maragu.dev/gomponents"
	hx "maragu.dev/gomponents-htmx"
	. "maragu.dev/gomponents/html"
)

func indexEl() Node {
	return Main(
		Class("flex-grow flex flex-col items-center pt-10 pb-20 px-4 sm:px-6"),
		Div(
			Class("w-full max-w-[960px] flex flex-col items-center text-center gap-8 py-12 md:py-20 animate-fade-in"),
			Div(
				Class("flex flex-col gap-4 max-w-2xl"),
				H1(
					Class("text-4xl sm:text-5xl md:text-6xl font-black tracking-tight text-slate-900 dark:text-white"),
					Text("Make your links"),
					Span(
						Class("text-[#2547f4]"),
						Text(" impossible "),
					),
					Text("to ignore."),
				),
				P(
					Class("text-lg text-slate-600 dark:text-slate-400 leading-relaxed"),
					Text("Shorten your links, expand your reach with advanced tracking and branding. Simple, fast, and secure."),
				),
			),
			Div(
				Class("w-full max-w-[640px] mt-4 relative group"),
				Div(
					Class("absolute -inset-1 bg-gradient-to-r from-blue-600 to-indigo-600 rounded-xl blur opacity-20 group-hover:opacity-40 transition duration-1000 group-hover:duration-200"),
				),
				Form(
					hx.Post("/short"),
					hx.DisabledElt("#short-button"),
					hx.Swap("outerHTML"),
					hx.Target("#result-container"),
					Class("relative flex flex-col sm:flex-row w-full bg-white dark:bg-slate-800 rounded-xl p-2 shadow-xl border border-slate-200 dark:border-slate-700"),
					Div(
						Class("flex-1 flex items-center px-3 h-14"),
						Span(
							Class("material-symbols-outlined text-slate-400 text-[22px] mr-3"),
							Text("link"),
						),
						Input(
							Name("long-url"),
							ID("long-url"),
							Class("w-full bg-transparent border-none text-slate-900 dark:text-white placeholder-slate-400 focus:ring-0 text-base font-medium"),
							Placeholder("Paste your long link here..."),
							Type("text"),
						),
					),
					Button(
						ID("short-button"),
						Type("submit"),
						Class("w-full cursor-pointer sm:w-auto mt-2 sm:mt-0 bg-[#2547f4] hover:bg-blue-700 text-white font-bold h-14 sm:h-auto px-8 rounded-lg transition-all transform active:scale-95 shadow-lg shadow-blue-500/30"),
						Text("Shorten"),
					),
				),

				Div(
					Class("absolute top-full left-0 right-0 mt-3 flex items-center gap-2 text-rose-500 text-sm font-semibold"),
					ID("error-message"),
				),
			),
			Div(
				Class("flex flex-wrap justify-center items-center gap-x-4 gap-y-3 mt-6"),
				Div(
					Class("flex items-center gap-2 px-4 py-1.5 bg-green-50 dark:bg-green-900/20 text-green-700 dark:text-green-300 rounded-full border border-green-200 dark:border-green-800 text-sm font-bold"),
					Span(
						Class("material-symbols-outlined text-[18px]"),
						Text("savings"),
					),
					Text("100% Free Forever"),
				),
				Div(
					Class("flex items-center gap-2 px-4 py-1.5 bg-blue-50 dark:bg-blue-900/20 text-blue-700 dark:text-blue-300 rounded-full border border-blue-200 dark:border-blue-800 text-sm font-bold"),
					Span(
						Class("material-symbols-outlined text-[18px]"),
						Text("no_accounts"),
					),
					Text("No Registration Required"),
				),
			),
		),
		Div(
			ID("result-container"),
			Class("hidden"),
		),
	)
}
