package nativeui

import "github.com/lobehub/lobe-mygo/pkg/lucide"

const articleSpeechPluginID = "kinpage.article-speech"

func (a *App) registerArticleSpeechPlugin() {
	a.plugins = append(a.plugins, nativePlugin{
		id: articleSpeechPluginID, title: "plugins.articleSpeech", description: "plugins.articleSpeechDesc",
		icon: lucide.Volume2, enabledByDefault: true, stop: a.stopArticleSpeech,
	})
}

func (a *App) stopArticleSpeech() {
	if a.speaker != nil {
		a.speaker.Stop()
	}
	a.ttsTitle = ""
}

// Speaker provides native text-to-speech playback without a browser WebView.
type Speaker interface {
	Speak(text string) error
	Stop()
	Speaking() bool
}
