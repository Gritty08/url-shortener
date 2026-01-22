package alias

import (
	"math/rand/v2"
	"strings"
)

const alp string = "qwertyuiopasdfghjklzxcvbnmQWERTYUIOPASDFGHJKLZXCVBNM"

func RandomAlias() string {
	alias := ""
	for i := 0; i < 12; i++ {
		alias += string(alp[rand.IntN(52)])
	}
	return alias
}

func CheckAlias(alias string) bool {
	for _, i := range alias {
		if !strings.Contains(alp, string(i)) {
			return false
		}
	}
	return true
}
