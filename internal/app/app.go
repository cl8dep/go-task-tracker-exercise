// Package app contains the core logic of the task tracker.
package app

import (
	"fmt"

	"tasktracker/internal/cli"
	"tasktracker/internal/db"
	"tasktracker/internal/db/entities"
	customerrors "tasktracker/internal/errors"
)

// Run starts the application with the given configuration.
func Run(args []string) error {

	_cli := cli.Cli{}
	listCommand := _cli.AddCommand("list", "list", listTasks)
	listCommand.AddArgument("status", cli.String).
		Optional().
		Accepted(string(entities.Todo), string(entities.InProgress), string(entities.Done))

	addCommand := _cli.AddCommand("add", "add [description]", addTask)
	addCommand.AddArgument("description", cli.String)

	upateCommand := _cli.AddCommand("update", "add [id] [description]", updateTask)
	upateCommand.AddArgument("id", cli.Int)
	upateCommand.AddArgument("description", cli.String)

	deleteCommand := _cli.AddCommand("delete", "delete [id]", deleteTask)
	deleteCommand.AddArgument("id", cli.Int)

	markInProgressCommand := _cli.AddCommand("mark-in-progress", "mark-in-progress [id]", markInProgress)
	markInProgressCommand.AddArgument("id", cli.Int)

	markDoneCommand := _cli.AddCommand("mark-done", "mark-done [id]", markDone)
	markDoneCommand.AddArgument("id", cli.Int)

	err := _cli.Run(args)
	return err
}

func listTasks(args *cli.Args) error {
	db, err := db.Open("db.json")
	if err != nil {
		return err
	}

	taskStatus := args.Get[string]("status")

	for _, task := range db.List() {
		if taskStatus != "" && task.Status != entities.TaskStatus(taskStatus) {
			continue
		}
		fmt.Println(task)
	}

	return nil
}

func addTask(args *cli.Args) error {
	db, err := db.Open("db.json")
	if err != nil {
		return err
	}

	task := entities.Task{
		Description: args.Get[string]("description"),
		Status:      entities.Todo,
	}
	addError := db.Add(&task)

	if addError != nil {
		return &customerrors.DbError{
			Message: "Db add failed",
			Cause:   addError,
		}
	}

	fmt.Printf("Task added successfully (ID: %d)", task.Id)

	return nil
}

func updateTask(args *cli.Args) error {
	db, err := db.Open("db.json")
	if err != nil {
		return err
	}

	taskId := args.Get[int]("id")

	updateError := db.Update(taskId, args.Get[string]("description"))

	if updateError != nil {
		return &customerrors.DbError{
			Message: "Db update failed",
			Cause:   updateError,
		}
	}

	fmt.Printf("Task updated successfully (ID: %d)", taskId)
	return nil
}

func deleteTask(args *cli.Args) error {
	db, err := db.Open("db.json")
	if err != nil {
		return err
	}

	taskId := args.Get[int]("id")

	removeError := db.Delete(taskId)

	if removeError != nil {
		return &customerrors.DbError{
			Message: "Db remove failed",
			Cause:   removeError,
		}
	}

	fmt.Printf("Task removed successfully (ID: %d)", taskId)
	return nil
}

func markInProgress(args *cli.Args) error {
	db, err := db.Open("db.json")
	if err != nil {
		return err
	}

	taskId := args.Get[int]("id")

	removeError := db.UpdateStatus(taskId, entities.InProgress)

	if removeError != nil {
		return &customerrors.DbError{
			Message: "Db remove failed",
			Cause:   removeError,
		}
	}

	fmt.Printf("Task updated successfully (ID: %d)", taskId)
	return nil
}

func markDone(args *cli.Args) error {
	db, err := db.Open("db.json")
	if err != nil {
		return err
	}

	taskId := args.Get[int]("id")

	removeError := db.UpdateStatus(taskId, entities.Done)

	if removeError != nil {
		return &customerrors.DbError{
			Message: "Db remove failed",
			Cause:   removeError,
		}
	}

	fmt.Printf("Task updated successfully (ID: %d)", taskId)
	return nil
}
