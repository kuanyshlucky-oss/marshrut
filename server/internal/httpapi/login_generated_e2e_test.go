//go:build integration

package httpapi

import (
	"strconv"
	"strings"
	"testing"
)

// Аккаунт, созданный админкой со сгенерированным логином и паролем, должен пускать в кабинет ровно с теми данными,
// что показала админка (раньше логин содержал заглавные буквы, а вход приводил его к нижнему регистру).
func TestAdminGeneratedCredentialsLogIn(t *testing.T) {
	e := newEnv(t)
	n := 0
	login := func(l, p string) (int, string) {
		n++ // у каждого входа свой IP, чтобы проверочные неверные пароли не включили блокировку по IP
		c, r := e.json("POST", "/api/auth/login", map[string]string{"email": l, "password": p}, ip("198.51.100."+strconv.Itoa(n)))
		s, _ := r["error"].(string)
		return c, s
	}

	for i := 0; i < 5; i++ {
		code, m := e.json("POST", "/api/admin/create-user", map[string]string{"name": "Gen"}, admin())
		if code != 200 {
			t.Fatalf("create-user: %d %v", code, m)
		}
		l, p := m["login"].(string), m["password"].(string)
		if l != strings.ToLower(l) {
			t.Errorf("сгенерированный логин %q содержит заглавные буквы", l)
		}
		cases := []struct{ name, login, pw string }{
			{"как показано", l, p},
			{"логин с пробелами", "  " + l + "  ", p},
			{"логин заглавными", strings.ToUpper(l), p},
			{"пароль с пробелом в конце", l, p + " "},
		}
		for _, c := range cases {
			if code, msg := login(c.login, c.pw); code != 200 {
				t.Errorf("%s: вход %d %s", c.name, code, msg)
			}
		}
		// неверный пароль по-прежнему не пускает
		if code, _ := login(l, p+"x"); code != 401 {
			t.Errorf("неверный пароль принят: %d", code)
		}
	}

	// старый аккаунт, созданный до исправления: логин с заглавными буквами в базе
	code, m := e.json("POST", "/api/admin/create-user", map[string]string{"name": "Old", "email": "old-user", "password": "OldPass123"}, admin())
	if code != 200 {
		t.Fatalf("create-user: %d %v", code, m)
	}
	if _, err := e.st.DB().Exec(`UPDATE users SET email = 'st-AbC123@marshrut.kz' WHERE email = 'old-user'`); err != nil {
		t.Fatal(err)
	}
	if code, msg := login("st-abc123@marshrut.kz", "OldPass123"); code != 200 {
		t.Errorf("старый аккаунт с заглавными в логине: %d %s", code, msg)
	}
	if code, _ := login("st-abc123@marshrut.kz", "OldPass124"); code != 401 {
		t.Errorf("неверный пароль старого аккаунта принят: %d", code)
	}
}
