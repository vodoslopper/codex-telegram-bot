package webretrieve

import (
	"codex-telegram-bot/internal/codexskill"
	_ "embed"
)

//go:embed skills/web-access-barriers/SKILL.md
var barrierSkill []byte

// InstallSkill replaces the former MCP instructions in the bot's dedicated home.
func InstallSkill(home string) error {
	return codexskill.InstallFile(home, "web-access-barriers/SKILL.md", barrierSkill)
}
