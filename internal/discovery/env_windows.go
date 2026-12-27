//go:build windows

package discovery

import (
	"os"
	"os/user"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows/registry"
)

func hydratePlatformEnvironment(snapshot *EnvSnapshot) {
	userEnv := readWindowsEnvKey(registry.CURRENT_USER, `Environment`)
	systemEnv := readWindowsEnvKey(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Control\Session Manager\Environment`)

	lookup := func(key string) string {
		return firstNonEmpty(
			os.Getenv(key),
			userEnv[strings.ToUpper(key)],
			systemEnv[strings.ToUpper(key)],
		)
	}

	if snapshot.HomeDir == "" {
		snapshot.HomeDir = lookup("USERPROFILE")
	}
	snapshot.AntigravityHomeEnv = expandWindowsEnv(lookup("ANTIGRAVITY_HOME"), snapshot.HomeDir, userEnv, systemEnv)
	snapshot.AppData = firstNonEmpty(os.Getenv("APPDATA"), expandWindowsEnv(userEnv["APPDATA"], snapshot.HomeDir, userEnv, systemEnv))
	if snapshot.AppData == "" && snapshot.HomeDir != "" {
		snapshot.AppData = filepath.Join(snapshot.HomeDir, "AppData", "Roaming")
	}
	snapshot.LocalAppData = firstNonEmpty(os.Getenv("LOCALAPPDATA"), expandWindowsEnv(userEnv["LOCALAPPDATA"], snapshot.HomeDir, userEnv, systemEnv))
	if snapshot.LocalAppData == "" && snapshot.HomeDir != "" {
		snapshot.LocalAppData = filepath.Join(snapshot.HomeDir, "AppData", "Local")
	}
	snapshot.TempDir = firstNonEmpty(
		os.Getenv("TEMP"),
		os.Getenv("TMP"),
		expandWindowsEnv(userEnv["TEMP"], snapshot.HomeDir, userEnv, systemEnv),
		expandWindowsEnv(userEnv["TMP"], snapshot.HomeDir, userEnv, systemEnv),
		os.TempDir(),
	)
	userPath := expandWindowsEnv(userEnv["PATH"], snapshot.HomeDir, userEnv, systemEnv)
	systemPath := expandWindowsEnv(systemEnv["PATH"], snapshot.HomeDir, userEnv, systemEnv)
	snapshot.Path = mergePathLists(os.Getenv("PATH"), userPath, systemPath)

	for _, passKey := range []string{"SYSTEMROOT", "SYSTEMDRIVE", "WINDIR", "COMSPEC", "USERNAME"} {
		if val := lookup(passKey); val != "" {
			snapshot.Extra[passKey] = expandWindowsEnv(val, snapshot.HomeDir, userEnv, systemEnv)
		}
	}
	if snapshot.Extra["USERNAME"] == "" {
		if currentUser, err := user.Current(); err == nil {
			name := strings.TrimSpace(currentUser.Username)
			if slashIdx := strings.LastIndexAny(name, `\/`); slashIdx >= 0 {
				name = name[slashIdx+1:]
			}
			if name != "" {
				snapshot.Extra["USERNAME"] = name
			}
		}
	}
}

func readWindowsEnvKey(root registry.Key, subPath string) map[string]string {
	values := map[string]string{}
	regKey, err := registry.OpenKey(root, subPath, registry.QUERY_VALUE)
	if err != nil {
		return values
	}
	defer regKey.Close()
	names, err := regKey.ReadValueNames(0)
	if err != nil {
		return values
	}
	for _, name := range names {
		val, _, err := regKey.GetStringValue(name)
		if err != nil {
			continue
		}
		values[strings.ToUpper(name)] = val
	}
	return values
}

func expandWindowsEnv(raw string, homeDir string, userEnv map[string]string, systemEnv map[string]string) string {
	if !strings.Contains(raw, "%") {
		return raw
	}
	expanded := raw
	replacements := map[string]string{
		"USERPROFILE":  homeDir,
		"SYSTEMROOT":   firstNonEmpty(os.Getenv("SystemRoot"), `C:\Windows`),
		"WINDIR":       firstNonEmpty(os.Getenv("WINDIR"), `C:\Windows`),
		"APPDATA":      firstNonEmpty(os.Getenv("APPDATA"), filepath.Join(homeDir, "AppData", "Roaming")),
		"LOCALAPPDATA": firstNonEmpty(os.Getenv("LOCALAPPDATA"), filepath.Join(homeDir, "AppData", "Local")),
	}
	for key, val := range systemEnv {
		if _, exists := replacements[key]; !exists && !strings.Contains(val, "%") {
			replacements[key] = val
		}
	}
	for key, val := range userEnv {
		if !strings.Contains(val, "%") {
			replacements[key] = val
		}
	}
	for key, val := range replacements {
		if val == "" {
			continue
		}
		expanded = replaceCaseInsensitive(expanded, "%"+key+"%", val)
	}
	return expanded
}

func replaceCaseInsensitive(source string, token string, replacement string) string {
	lowerSource := strings.ToLower(source)
	lowerToken := strings.ToLower(token)
	var builder strings.Builder
	cursor := 0
	for {
		matchIdx := strings.Index(lowerSource[cursor:], lowerToken)
		if matchIdx < 0 {
			builder.WriteString(source[cursor:])
			return builder.String()
		}
		builder.WriteString(source[cursor : cursor+matchIdx])
		builder.WriteString(replacement)
		cursor += matchIdx + len(token)
	}
}
