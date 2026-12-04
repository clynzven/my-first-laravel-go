package feature_test

import (
	"fmt"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestTheTaskListStartsEmpty(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).GetJSON("/api/tasks").AssertOK().AssertJSONCount("", 0)
}

func TestTheListShowsEveryTask(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.CreateMany(3, factories.Task)

	client.ActingAs(&user).GetJSON("/api/tasks").AssertOK().AssertJSONCount("", 3)
}

func TestOneTaskCanBeShown(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	task := client.Create(factories.Task)

	client.ActingAs(&user).GetJSON(fmt.Sprintf("/api/tasks/%d", task.ID)).
		AssertOK().
		AssertJSONPath("title", task.Title)
}

func TestAMissingTaskIsA404(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).GetJSON("/api/tasks/999999").AssertNotFound()
}
