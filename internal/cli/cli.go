package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	
	"task-manager/internal/task"
)

func Run(in io.Reader, out io.Writer, svc *task.Service) error {
	scanner := bufio.NewScanner(in)

	for {
		fmt.Fprint(out, "Enter your command: ")

		if !scanner.Scan() {
			return scanner.Err()
		}

		fields := strings.Fields(scanner.Text())
		if len(fields) == 0 {
			continue
		}

		switch fields[0] {
		case "exit":
			fmt.Fprintln(out, "See you soon...")
			return nil
		case "add":
			title := strings.Join(fields[1:], " ")
			t, err := svc.Add(title)
			if err != nil {
				fmt.Fprintf(out, "Error: %s\n", err)
				continue
			}
			fmt.Fprintf(out, "You added: %s (id=%d)\n", t.Title, t.ID)

		case "done":
			id, err := parseID(fields)
			if err != nil {
				fmt.Fprintf(out, "Error: %s\n", err)
				continue
			}
			t, err := svc.Complete(id)
			if err != nil {
				fmt.Fprintf(out, "Error: %s\n", err)
				continue
			}
			fmt.Fprintf(out, "You done: %s\n", t.Title)

		case "delete":
			id, err := parseID(fields)
			if err != nil {
				fmt.Fprintf(out, "Error: %s\n", err)
				continue
			}
			t, err := svc.Delete(id)
			if err != nil {
				fmt.Fprintf(out, "Error: %s\n", err)
				continue
			}
			fmt.Fprintf(out, "You deleted: %s\n", t.Title)

		case "list":
			tasks, err := svc.List()
			if err != nil {
				fmt.Fprintf(out, "Error: %s\n", err)
				continue
			}
			if len(tasks) == 0 {
				fmt.Fprintln(out, "Tasks list is empty")
				continue
			}
			fmt.Fprintln(out, "===== Tasks =====")
			for _, t := range tasks {
				fmt.Fprintf(out, "%s ID=%d Status: %s\n", t.Title, t.ID, t.Status)
			}
		case "help":
			fmt.Fprintln(out, "Commands: add ... , done ... , delete ... , list, exit")
		default:
			fmt.Fprintln(out, "Unknown command")
		}
	}
}

func parseID(fields []string) (int, error) {
	if len(fields) < 2 {
		return 0, errors.New("enter task id")
	}
	taskID, err := strconv.Atoi(fields[1])
	if err != nil {
		return 0, errors.New("invalid id")
	}
	return taskID, nil
}
