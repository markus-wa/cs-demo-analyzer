package cs2

import (
	"github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs"
	events "github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs/events"
)

func createEsplayAnalyzer(analyzer *Analyzer) {
	parser := analyzer.parser
	matchStarted := false

	analyzer.matchStarted = func() bool {
		return matchStarted
	}

	demoinfocs.On(parser, func(event events.MatchStartedChanged) {
		matchStarted = event.NewIsStarted
		if matchStarted {
			analyzer.processMatchStart()
		}
	})

	demoinfocs.On(parser, analyzer.defaultRoundFreezetimeChangedHandler)

	demoinfocs.On(parser, analyzer.defaultRoundStartHandler)

	demoinfocs.On(parser, analyzer.defaultRoundEndOfficiallyHandler)

	demoinfocs.On(parser, analyzer.defaultAnnouncementWinPanelMatchHandler)
}
