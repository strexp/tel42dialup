package supervisor

import "strings"

// instanceEnv returns base with the given variables replaced instead of
// appended. getenv() returns the first match, so appending a second SIP_LOGIN
// would not override one inherited from the container.
func instanceEnv(base []string, overrides map[string]string) []string {
	env := make([]string, 0, len(base)+len(overrides))
	for _, item := range base {
		key := item
		if i := strings.IndexByte(item, '='); i >= 0 {
			key = item[:i]
		}
		if _, replaced := overrides[key]; replaced {
			continue
		}
		env = append(env, item)
	}
	for key, value := range overrides {
		env = append(env, key+"="+value)
	}
	return env
}
