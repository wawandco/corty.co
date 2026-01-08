package shortener

import (
	"cortyco/internal/system/models"
	"fmt"

	lucide "github.com/eduardolat/gomponents-lucide"
	. "maragu.dev/gomponents"
	hx "maragu.dev/gomponents-htmx"
	. "maragu.dev/gomponents/html"
)

func resultEl(url models.URL) Node {
	shortenURL := fmt.Sprintf("%v%v", baseURL, url.Shorten)

	return Div(
		ID("result-container"),
		Class("w-full max-w-[720px] mt-4"),
		Div(
			Class("bg-white dark:bg-slate-800 rounded-xl border border-slate-200 dark:border-slate-700 shadow-sm overflow-hidden"),
			Div(
				Class("p-4 sm:p-6 flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4"),
				Div(
					Class("flex items-start gap-4 flex-1 min-w-0"),
					Div(
						Class("hidden sm:flex shrink-0 size-12 rounded-lg bg-slate-100 dark:bg-slate-700 items-center justify-center text-slate-600 dark:text-slate-300"),
						lucide.QrCode(),
					),
					Div(
						Class("flex flex-col gap-1 min-w-0 w-full"),
						Div(
							Class("flex items-center gap-2"),
							A(
								Class("text-[#2547f4] text-lg font-bold hover:underline truncate"),
								Href(shortenURL),
								Text(shortenURL),
								Attr("target", "_blank"),
							),
							Span(
								Class("px-2 py-0.5 rounded text-[10px] font-bold bg-green-100 text-green-700 dark:bg-green-900/30 dark:text-green-400 uppercase tracking-wide"),
								Text("Active"),
							),
						),
						P(
							Class("text-slate-500 dark:text-slate-400 text-sm truncate pr-4 font-medium"),
							Text(url.Original),
						),
					),
				),
				Div(
					Class("flex items-center gap-2 w-full sm:w-auto pt-2 sm:pt-0 border-t sm:border-t-0 border-slate-100 dark:border-slate-700"),
					Button(
						Attr("onclick", "downloadQR('"+url.Shorten+"')"),
						Class("relative cursor-pointer flex-1 sm:flex-none flex items-center justify-center gap-2 px-4 py-2 rounded-lg text-sm font-bold bg-slate-100 dark:bg-slate-700 hover:bg-slate-200 dark:hover:bg-slate-600 text-slate-700 dark:text-slate-300 transition-colors"),
						lucide.Download(
							Class("text-[18px]"),
						),
						Span(
							lucide.QrCode(
								Class("size-7"),
							),
						),
					),
					Button(
						Attr("onclick", "copy('"+shortenURL+"')"),
						Class("relative cursor-pointer flex-1 sm:flex-none flex items-center justify-center gap-2 px-4 py-2 rounded-lg text-sm font-bold bg-[#2547f4]/10 hover:bg-[#2547f4]/20 text-[#2547f4] transition-colors"),
						lucide.Copy(
							Class("text-[18px]"),
						),
						Span(
							Text("Copy"),
						),
						I(
							ID("copied-tooltip"),
							Class("absolute -top-7 text-xs bg-gray-800 text-white rounded-full px-2 py-1 opacity-0 transition-opacity"),
							Text("Copied"),
						),
					),
				),
			),
		),
		Script(Raw(
			`function copy(text) {
				navigator.clipboard.writeText(text);
				const tooltip = document.getElementById('copied-tooltip');
				tooltip.style.opacity = 1;
				
				setTimeout(() => {
					tooltip.style.opacity = 0;
				}, 1000);
			}

			function downloadQR(code) {
				try {
					const link = document.createElement('a');
					link.href = '/qr/' + code;
					link.download = 'qrcode-' + code + '.png';
					document.body.appendChild(link);
					link.click();
					document.body.removeChild(link);
				} catch (error) {
					console.error('Failed to download QR code:', error);
				}
			}`,
		)),
	)
}

func resultElErr(errorMessage string) Node {
	return Div(
		Class("absolute top-full left-0 right-0 mt-3 flex items-center gap-2 text-rose-500 text-sm font-semibold"),
		ID("error-message"),
		hx.SwapOOB("outerHTML:#error-message"),
		Span(
			Text(errorMessage),
		),
	)
}
