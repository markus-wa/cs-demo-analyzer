package cs2

import (
	"github.com/akiver/cs-demo-analyzer/internal/modelaccess"
	"github.com/akiver/cs-demo-analyzer/pkg/api/constants"
	"github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs"
	events "github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs/events"
	st "github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs/sendtables"
)

func createRenownAnalyzer(analyzer *Analyzer) {
	parser := analyzer.parser
	match := analyzer.match
	modelaccess.SetGameModeStr(match, constants.GameModeStrCompetitive)
	matchStarted := false
	isGamePaused := false

	analyzer.matchStarted = func() bool {
		return matchStarted
	}

	demoinfocs.On(parser, func(events.DataTablesParsed) {
		parser.ServerClasses().FindByName("CCSGameRulesProxy").OnEntityCreated(func(entity *st.Entity) {
			entity.Property("m_pGameRules.m_bTechnicalTimeOut").OnUpdate(func(val st.PropertyValue) {
				isGamePaused = val.BoolVal()
			})
		})
	})

	demoinfocs.On(parser, func(event events.PlayerConnect) {
		if isGamePaused {
			analyzer.createOrUpdatePlayerEconomy(event.Player)
		}
	})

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
