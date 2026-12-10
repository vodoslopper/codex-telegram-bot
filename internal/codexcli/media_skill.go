package codexcli

import (
	_ "embed"

	"codex-telegram-bot/internal/codexskill"
)

//go:embed skills/telegram-media/SKILL.md
var mediaSkill []byte

//go:embed skills/telegram-media/references/report.tex
var reportTemplate []byte

func installMediaSkill(home string) error {
	if err := codexskill.InstallFile(home, "telegram-media/references/report.tex", reportTemplate); err != nil {
		return err
	}
	return codexskill.InstallFile(home, "telegram-media/SKILL.md", mediaSkill)
}
