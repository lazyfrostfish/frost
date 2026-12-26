package appui

import (
	"github.com/egoist/mygo"
	_ "github.com/egoist/mygo/locales/zh-Hans"
	"github.com/egoist/mygo/ui"
)

// appLang mirrors the persisted interface language ("zh" or "en") as a
// signal so reactive text can follow it. setLanguage is the persisted
// setting; the MyGo locale is also switched so its built-in menus and
// controls (editor context menus, dialogs, ...) follow the same language.
var appLang = ui.NewSignal("zh")

func isEnglish() bool { return appLang.Peek() == "en" }

// tr returns the simplified-Chinese or English text for the active UI
// language. For static text built once, read appLang.Get() in a Dynamic
// wrapper when live switching is needed.
func tr(zh, en string) string {
	if isEnglish() {
		return en
	}
	return zh
}

// trSig is a signal-reading variant of tr for reactive text elements.
func trSig(zh, en string) func() string {
	return func() string {
		appLang.Get()
		return tr(zh, en)
	}
}

// applyAppLanguage installs the chosen UI language on MyGo's locale system
// and mirrors it to appLang.
func applyAppLanguage(v string) {
	lang := "zh"
	if v == "en" {
		lang = "en"
	}
	appLang.Set(lang)
	// "zh-Hans" and "en" are the languages the bundled app catalog can show;
	// MyGo's own strings are translated by the imported zh-Hans catalog.
	if lang == "en" {
		mygo.App.SetLocale("en")
	} else {
		mygo.App.SetLocale("zh-Hans")
	}
}
