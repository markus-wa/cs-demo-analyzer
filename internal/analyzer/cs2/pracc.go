package cs2

import (
	"github.com/akiver/cs-demo-analyzer/internal/modelaccess"
	"github.com/akiver/cs-demo-analyzer/pkg/api/constants"
	"github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs"
)

func createPraccAnalyzer(analyzer *Analyzer) {
	match := analyzer.match
	modelaccess.SetGameModeStr(match, constants.GameModeStrCompetitive)
	parser := analyzer.parser
	matchStarted := true // PRACC servers start demo recording only when the match really starts

	analyzer.matchStarted = func() bool {
		return matchStarted
	}

	demoinfocs.On(parser, analyzer.defaultRoundStartHandler)
	demoinfocs.On(parser, analyzer.defaultRoundFreezetimeChangedHandler)
	demoinfocs.On(parser, analyzer.defaultRoundEndOfficiallyHandler)
	demoinfocs.On(parser, analyzer.defaultAnnouncementWinPanelMatchHandler)
}
