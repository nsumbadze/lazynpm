package execsafe

import "github.com/jesseduffield/lazynpm/internal/pm"

type RiskCategory string

const (
	RiskCategorySafe        RiskCategory = "safe"
	RiskCategoryLifecycle   RiskCategory = "lifecycle"
	RiskCategoryScript      RiskCategory = "script"
	RiskCategoryDestructive RiskCategory = "destructive"
	RiskCategoryUnknown     RiskCategory = "unknown"
)

type RiskInfo struct {
	Level                pm.RiskLevel
	Category             RiskCategory
	RequiresConfirmation bool
	Reasons              []string
	Warnings             []ScriptWarning
}

func ClassifyRisk(kind pm.CommandKind) RiskInfo {
	switch kind {
	case pm.CommandKindInstall, pm.CommandKindAdd, pm.CommandKindUpdate:
		return RiskInfo{
			Level:                pm.RiskLevelMedium,
			Category:             RiskCategoryLifecycle,
			RequiresConfirmation: true,
			Reasons:              []string{"package-manager lifecycle scripts may run"},
		}
	case pm.CommandKindRemove:
		return RiskInfo{
			Level:                pm.RiskLevelHigh,
			Category:             RiskCategoryDestructive,
			RequiresConfirmation: true,
			Reasons:              []string{"dependency removal changes package state"},
		}
	case pm.CommandKindPublish:
		return RiskInfo{
			Level:                pm.RiskLevelHigh,
			Category:             RiskCategoryDestructive,
			RequiresConfirmation: true,
			Reasons:              []string{"publish can release package artifacts"},
		}
	case pm.CommandKindRunScript:
		return RiskInfo{
			Level:                pm.RiskLevelMedium,
			Category:             RiskCategoryScript,
			RequiresConfirmation: true,
			Reasons:              []string{"package.json script execution requires confirmation"},
		}
	case pm.CommandKindPack, pm.CommandKindAudit:
		return RiskInfo{
			Level:                pm.RiskLevelLow,
			Category:             RiskCategorySafe,
			RequiresConfirmation: false,
			Reasons:              []string{"command does not run dependency lifecycle scripts by default"},
		}
	default:
		return RiskInfo{
			Level:                pm.RiskLevelHigh,
			Category:             RiskCategoryUnknown,
			RequiresConfirmation: true,
			Reasons:              []string{"unknown command kind requires confirmation"},
		}
	}
}

func riskAtLeast(got pm.RiskLevel, want pm.RiskLevel) bool {
	return riskRank(got) >= riskRank(want)
}

func riskRank(level pm.RiskLevel) int {
	switch level {
	case pm.RiskLevelLow:
		return 1
	case pm.RiskLevelMedium:
		return 2
	case pm.RiskLevelHigh:
		return 3
	default:
		return 0
	}
}
