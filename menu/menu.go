package main

import (
	"bufio"
	"fmt"
	"os"
	"os/user"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
)

var validName = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)

const menuWidth = 64

func runMenu() {
	time.Sleep(800 * time.Millisecond)
	dropPrivs()
	clearScreen()
	printIssue()
	r := bufio.NewReader(os.Stdin)
	r.ReadString('\n')
	r.ReadString('\n')
	clearScreen()
	printHelp()

	entries := menuEntries()
	for {
		fmt.Print("Selection> ")
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		input := strings.TrimSpace(line)
		if input == "" {
			continue
		}
		if len(input) >= 32 {
			fmt.Println("Input too long (max 31 characters).")
			continue
		}
		var matched *Command
		if n, err := strconv.Atoi(input); err == nil {
			if n >= 1 && n <= len(entries) {
				matched = &entries[n-1]
			}
		} else if validName.MatchString(input) && input != "." && input != ".." {
			matched = findEntry(input, entries)
		} else {
			fmt.Println("Invalid input. Type 'help' for the menu.")
			continue
		}
		if matched == nil {
			fmt.Println("Unknown option. Type 'help' for the menu.")
			continue
		}
		switch matched.Name {
		case "exit":
			fmt.Println()
			fmt.Println("Thank you for calling Gensokyo Telephony Network. Goodbye!")
			return
		case "help":
			printHelp()
			continue
		default:
			matched.Run()
		}
	}
}

func menuEntries() []Command {
	entries := make([]Command, 0, len(commands)+2)
	entries = append(entries, commands...)
	entries = append(entries,
		Command{Name: "help", Desc: "Show this menu", Run: nil},
		Command{Name: "exit", Desc: "Disconnect", Run: nil},
	)
	return entries
}

func findEntry(name string, entries []Command) *Command {
	for i := range entries {
		if entries[i].Name == name {
			return &entries[i]
		}
	}
	return nil
}

func printHelp() {
	entries := menuEntries()
	nameW := 0
	for _, e := range entries {
		if len(e.Name) > nameW {
			nameW = len(e.Name)
		}
	}
	rule := "+" + strings.Repeat("-", menuWidth) + "+"
	fmt.Println()
	fmt.Println(rule)
	fmt.Println(centerLine("Gensokyo Telephony Network - Main Menu", menuWidth))
	fmt.Println(rule)
	for i, e := range entries {
		content := fmt.Sprintf("   [%d]  %s  %s", i+1, padRight(e.Name, nameW), e.Desc)
		fmt.Println(boxLine(content, menuWidth))
	}
	fmt.Println(rule)
	fmt.Println(boxLine("  Enter a number or a command name.", menuWidth))
	fmt.Println(rule)
	fmt.Println()
}

func centerLine(title string, w int) string {
	pad := w - len(title)
	if pad < 0 {
		pad = 0
	}
	l := pad / 2
	r := pad - l
	return "|" + strings.Repeat(" ", l) + title + strings.Repeat(" ", r) + "|"
}

func boxLine(content string, w int) string {
	pad := w - len(content)
	if pad < 0 {
		pad = 0
	}
	return "|" + content + strings.Repeat(" ", pad) + "|"
}

func padRight(s string, w int) string {
	if len(s) >= w {
		return s
	}
	return s + strings.Repeat(" ", w-len(s))
}

func clearScreen() {
	fmt.Print("\033[2J\033[H")
}

func printIssue() {
	data, err := os.ReadFile("/etc/issue.dial")
	if err != nil {
		return
	}
	os.Stdout.Write(data)
}

func dropPrivs() {
	if os.Getuid() != 0 {
		return
	}
	u, err := user.Lookup("dialuser")
	if err != nil {
		fmt.Fprintln(os.Stderr, "warning: dialuser not found, running as root:", err)
		return
	}
	uid, _ := strconv.Atoi(u.Uid)
	gid, _ := strconv.Atoi(u.Gid)
	_ = syscall.Setgroups([]int{})
	if err := syscall.Setgid(gid); err != nil {
		fmt.Fprintln(os.Stderr, "warning: setgid:", err)
		return
	}
	if err := syscall.Setuid(uid); err != nil {
		fmt.Fprintln(os.Stderr, "warning: setuid:", err)
		return
	}
}
