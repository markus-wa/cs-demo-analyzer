package cs2

import (
	"github.com/akiver/cs-demo-analyzer/internal/modelaccess"
	"github.com/akiver/cs-demo-analyzer/pkg/api/constants"
	"github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs"
	events "github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs/events"
)

func createEsportalAnalyzer(analyzer *Analyzer) {
	match := analyzer.match
	modelaccess.SetGameModeStr(match, constants.GameModeStrCompetitive)
	parser := analyzer.parser
	isMatchStarted := false

	analyzer.matchStarted = func() bool {
		return isMatchStarted
	}

	demoinfocs.On(parser, func(event events.MatchStartedChanged) {
		if !event.OldIsStarted && event.NewIsStarted {
			isMatchStarted = true
			analyzer.processMatchStart()
		}
	})

	demoinfocs.On(parser, analyzer.defaultRoundFreezetimeChangedHandler)

	demoinfocs.On(parser, analyzer.defaultRoundStartHandler)

	demoinfocs.On(parser, analyzer.defaultRoundEndOfficiallyHandler)

	demoinfocs.On(parser, analyzer.defaultAnnouncementWinPanelMatchHandler)
}
