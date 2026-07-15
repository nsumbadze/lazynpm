package execsafe

import (
	"regexp"
	"strings"

	"github.com/jesseduffield/lazynpm/internal/pm"
)

const maxScriptCommandInspectionLength = 4096

type ScriptWarningCode string

const (
	ScriptWarningCurlPipeShell        ScriptWarningCode = "curl_pipe_shell"
	ScriptWarningWgetPipeShell        ScriptWarningCode = "wget_pipe_shell"
	ScriptWarningRecursiveRemove      ScriptWarningCode = "recursive_remove"
	ScriptWarningSudo                 ScriptWarningCode = "sudo"
	ScriptWarningEval                 ScriptWarningCode = "eval"
	ScriptWarningBase64PipeShell      ScriptWarningCode = "base64_pipe_shell"
	ScriptWarningShellRCWrite         ScriptWarningCode = "shell_rc_write"
	ScriptWarningDownloadExecute      ScriptWarningCode = "download_execute"
	ScriptWarningChmodExecute         ScriptWarningCode = "chmod_execute"
	ScriptWarningNodeEvalPayload      ScriptWarningCode = "node_eval_payload"
	ScriptWarningShellExecution       ScriptWarningCode = "shell_execution"
	ScriptWarningShellDownloadCommand ScriptWarningCode = "shell_download_command"
	ScriptWarningLifecycleHomeAccess  ScriptWarningCode = "lifecycle_home_access"
)

type ScriptWarning struct {
	Code    ScriptWarningCode
	Message string
}

type PackageScriptWarning struct {
	ScriptName pm.ScriptName
	Warning    ScriptWarning
}

type scriptWarningRule struct {
	code    ScriptWarningCode
	message string
	pattern *regexp.Regexp
}

var scriptWarningRules = []scriptWarningRule{
	{ScriptWarningCurlPipeShell, "script downloads with curl and pipes to a shell", regexp.MustCompile(`\bcurl\b[^|]*\|\s*(?:/(?:usr/)?bin/)?(?:sh|bash)\b`)},
	{ScriptWarningWgetPipeShell, "script downloads with wget and pipes to a shell", regexp.MustCompile(`\bwget\b[^|]*\|\s*(?:/(?:usr/)?bin/)?(?:sh|bash)\b`)},
	{ScriptWarningRecursiveRemove, "script recursively removes files", regexp.MustCompile(`\brm\s+(?:(?:-[a-z]*r[a-z]*f[a-z]*|-[a-z]*f[a-z]*r[a-z]*)\b|(?:-[a-z]*r[a-z]*|--recursive)\b\s+(?:-[a-z]*f[a-z]*|--force)\b|(?:-[a-z]*f[a-z]*|--force)\b\s+(?:-[a-z]*r[a-z]*|--recursive)\b)`)},
	{ScriptWarningShellExecution, "script invokes a shell interpreter directly", regexp.MustCompile(`(?:^|[;&|]\s*)/(?:usr/)?bin/(?:sh|bash)\b`)},
	{ScriptWarningShellDownloadCommand, "script asks a shell to run downloaded text", regexp.MustCompile(`(?:^|[;&|]\s*)(?:/(?:usr/)?bin/)?(?:sh|bash)\s+-c\b.*\b(?:curl|wget)\b`)},
	{ScriptWarningSudo, "script invokes sudo", regexp.MustCompile(`\bsudo\b`)},
	{ScriptWarningEval, "script evaluates dynamic shell text", regexp.MustCompile(`\beval\b`)},
	{ScriptWarningBase64PipeShell, "script decodes base64 data and pipes it to a shell", regexp.MustCompile(`\bbase64\s+(?:-[^\s]*d[^\s]*|--decode)\b[^|]*\|\s*(?:/(?:usr/)?bin/)?(?:sh|bash)\b`)},
	{ScriptWarningShellRCWrite, "script writes to a shell startup file", regexp.MustCompile(`(?:>|>>)\s*(?:~|\$home)/\.(?:bashrc|zshrc|profile|bash_profile)\b`)},
	{ScriptWarningDownloadExecute, "script downloads a file and executes it", regexp.MustCompile(`\b(?:curl|wget)\b.*(?:\s-o\s+|\s--output\s+|\s--output-document=).*(&&|;).*\b(?:sh|bash|node)\b`)},
	{ScriptWarningChmodExecute, "script marks a file executable and runs it", regexp.MustCompile(`\bchmod\s+\+x\b.*(&&|;).*\b(?:sh|bash|\./)`)},
	{ScriptWarningNodeEvalPayload, "script runs node -e with eval-like encoded payload handling", regexp.MustCompile(`\bnode\s+-e\b.*\b(?:eval|atob|base64|buffer\.from)\b`)},
}

func InspectScriptCommand(raw string) RiskInfo {
	warnings := inspectScriptWarnings(raw)
	if len(warnings) == 0 {
		return RiskInfo{Level: pm.RiskLevelLow, Category: RiskCategorySafe, RequiresConfirmation: false}
	}

	reasons := make([]string, 0, len(warnings))
	for _, warning := range warnings {
		reasons = append(reasons, warning.Message)
	}
	return RiskInfo{
		Level:                pm.RiskLevelHigh,
		Category:             RiskCategoryScript,
		RequiresConfirmation: true,
		Reasons:              reasons,
		Warnings:             warnings,
	}
}

func ValidatePackageScripts(scripts map[string]string) []PackageScriptWarning {
	warnings := make([]PackageScriptWarning, 0)
	for name, command := range scripts {
		scriptName := pm.NewScriptName(name)
		for _, warning := range inspectScriptWarnings(command) {
			warnings = append(warnings, PackageScriptWarning{ScriptName: scriptName, Warning: warning})
		}
		if isLifecycleScriptName(name) && touchesHomeConfig(command) {
			warnings = append(warnings, PackageScriptWarning{
				ScriptName: scriptName,
				Warning: ScriptWarning{
					Code:    ScriptWarningLifecycleHomeAccess,
					Message: "lifecycle script reads or writes home configuration",
				},
			})
		}
	}
	return warnings
}

func inspectScriptWarnings(raw string) []ScriptWarning {
	normalized := normalizeScriptCommand(raw)
	warnings := make([]ScriptWarning, 0)
	for _, rule := range scriptWarningRules {
		if rule.pattern.MatchString(normalized) {
			warnings = append(warnings, ScriptWarning{Code: rule.code, Message: rule.message})
		}
	}
	return warnings
}

func normalizeScriptCommand(raw string) string {
	if len(raw) > maxScriptCommandInspectionLength {
		raw = raw[:maxScriptCommandInspectionLength]
	}
	return strings.Join(strings.Fields(strings.ToLower(raw)), " ")
}

func isLifecycleScriptName(name string) bool {
	switch strings.ToLower(name) {
	case "preinstall", "install", "postinstall", "prepublish", "prepare":
		return true
	default:
		return false
	}
}

func touchesHomeConfig(raw string) bool {
	normalized := normalizeScriptCommand(raw)
	return strings.Contains(normalized, "$home/.npmrc") || strings.Contains(normalized, "~/.npmrc") ||
		strings.Contains(normalized, "$home/.ssh") || strings.Contains(normalized, "~/.ssh")
}
