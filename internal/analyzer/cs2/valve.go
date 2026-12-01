package cs2

import (
	"github.com/akiver/cs-demo-analyzer/internal/modelaccess"
	"github.com/akiver/cs-demo-analyzer/pkg/api/constants"
	"github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs"
	events "github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs/events"
	"github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs/msg"
)

func createValveAnalyzer(analyzer *Analyzer) {
	parser := analyzer.parser
	match := analyzer.match
	analyzer.matchStarted = parser.GameState().IsMatchStarted

	demoinfocs.OnNetMessage(parser, func(srvInfo *msg.CSVCMsg_ServerInfo) {
		modelaccess.SetGameModeStr(match, constants.GameModeStr(srvInfo.GameSessionConfig.GetGamemode()))
	})

	demoinfocs.On(parser, func(event events.MatchStart) {
		currentRound := analyzer.currentRound
		currentRound.StartFrame = parser.CurrentFrame()
		currentRound.StartTick = analyzer.currentTick()
		analyzer.updateTeamNames()
	})

	demoinfocs.On(parser, func(event events.MatchStartedChanged) {
		isMatchStarted := !event.OldIsStarted && event.NewIsStarted
		if isMatchStarted {
			currentRound := analyzer.currentRound
			currentRound.TeamASide = *match.TeamA.CurrentSide
			currentRound.TeamBSide = *match.TeamB.CurrentSide
		}
	})

	demoinfocs.On(parser, func(event events.GameHalfEnded) {
		analyzer.isFirstRoundOfHalf = true
	})

	demoinfocs.On(parser, analyzer.defaultRoundFreezetimeChangedHandler)

	demoinfocs.On(parser, analyzer.defaultRoundStartHandler)

	demoinfocs.On(parser, analyzer.defaultRoundEndOfficiallyHandler)

	demoinfocs.On(parser, analyzer.defaultAnnouncementWinPanelMatchHandler)
}
