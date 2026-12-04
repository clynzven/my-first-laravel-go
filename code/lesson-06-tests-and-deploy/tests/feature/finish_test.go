package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestCreatingTwoTasksStoresTwoRows(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, tokenFor("secret-token"))
	authed := client.WithToken("secret-token")

	for _, title := range []string{"First", "Second"} {
		authed.PostJSON("/api/tasks", map[string]any{"title": title}).AssertCreated()
	}

	authed.AssertDatabaseCount("tasks", 2)
}
