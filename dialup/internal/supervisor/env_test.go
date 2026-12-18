package supervisor

import (
	"strings"
	"testing"
)

func TestInstanceEnvReplacesInheritedValue(t *testing.T) {
	env := instanceEnv([]string{"PATH=/bin", "SIP_LOGIN=inherited:inherited@inherited"}, map[string]string{
		"SIP_LOGIN": "override:override@override",
	})

	var login []string
	for _, item := range env {
		if strings.HasPrefix(item, "SIP_LOGIN=") {
			login = append(login, item)
		}
	}
	if len(login) != 1 || login[0] != "SIP_LOGIN=override:override@override" {
		t.Errorf("SIP_LOGIN entries = %v", login)
	}
}
