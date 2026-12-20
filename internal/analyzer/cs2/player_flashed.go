package cs2

import (
	"github.com/akiver/cs-demo-analyzer/pkg/api/constants"

	dem "github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs"
	common "github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs/cs"
	events "github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs/events"
)

// flashDuration returns the networked flash duration in seconds of the pawn the player controls (the bot's while
// controlling a bot). common.Player.FlashDuration() cuts it to nanoseconds, which changes the last digits of the output.
func flashDuration(player *common.Player, gameState *dem.GameState) float32 {
	playerEntity := player.Entity()
	if playerEntity == nil {
		return 0
	}

	pawn, exists := playerEntity.PropertyValue("m_hPawn")
	if !exists || pawn.Any == nil {
		return 0
	}

	pawnEntity := gameState.EntityByHandle(pawn.Handle())
	if pawnEntity == nil {
		return 0
	}

	duration, exists := pawnEntity.PropertyValue("m_flFlashDuration")
	if !exists || duration.Any == nil {
		return 0
	}

	return duration.Float()
}

func newPlayerFlashed(analyzer *Analyzer, event events.PlayerFlashed) *PlayerFlashed {
	parser := analyzer.parser

	return &PlayerFlashed{
		Frame:                   parser.CurrentFrame(),
		Tick:                    analyzer.currentTick(),
		RoundNumber:             analyzer.currentRound.Number,
		Duration:                flashDuration(event.Player, parser.GameState()),
		FlashedName:             event.Player.Name(),
		FlashedSteamID64:        event.Player.SteamID64(),
		FlashedSide:             constants.Side(event.Player.Team()),
		IsFlashedControllingBot: event.Player.IsControllingBot(),
		FlasherName:             event.Attacker.Name(),
		FlasherSteamID64:        event.Attacker.SteamID64(),
		FlasherSide:             constants.Side(event.Attacker.Team()),
		IsFlasherControllingBot: event.Attacker.IsControllingBot(),
	}
}
