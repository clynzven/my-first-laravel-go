package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestATaskCanBeCreated(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).PostJSON("/api/tasks", map[string]any{"title": "Write lesson four"}).
		AssertCreated().
		AssertJSON(map[string]any{"title": "Write lesson four", "done": false})

	client.AssertDatabaseHas("tasks", db.Values{"title": "Write lesson four"})
}

func TestATaskNeedsATitle(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).PostJSON("/api/tasks", map[string]any{}).
		AssertUnprocessable().
		AssertInvalid("title")

	client.AssertDatabaseCount("tasks", 0)
}

func TestATitleCannotBeTooLong(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).PostJSON("/api/tasks", map[string]any{"title": strings.Repeat("a", 256)}).
		AssertUnprocessable().
		AssertInvalid("title")
}
