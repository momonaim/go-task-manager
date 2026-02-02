package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Task struct {
	Title       string
	Description string
	Completed   bool
}

type Model struct {
	tasks        []Task
	cursor       int
	selected     map[int]struct{}
	addingTask   bool
	newTaskTitle string
	inputBuffer  string
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.addingTask {
			switch msg.String() {
			case "enter":
				if m.inputBuffer != "" {
					m.tasks = append(m.tasks, Task{Title: m.inputBuffer, Completed: false})
				}
				m.addingTask = false
				m.inputBuffer = ""
			case "esc":
				m.addingTask = false
				m.inputBuffer = ""
			case "backspace":
				if len(m.inputBuffer) > 0 {
					m.inputBuffer = m.inputBuffer[:len(m.inputBuffer)-1]
				}
			default:
				if len(msg.String()) == 1 {
					m.inputBuffer += msg.String()
				}
			}
			return m, nil
		}
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.tasks)-1 {
				m.cursor++
			}
		case " ":
			if _, ok := m.selected[m.cursor]; ok {
				delete(m.selected, m.cursor)
			} else {
				m.selected[m.cursor] = struct{}{}
			}
		case "enter":
			if len(m.tasks) > 0 {
				m.tasks[m.cursor].Completed = !m.tasks[m.cursor].Completed
			}
		case "a":
			m.addingTask = true
			m.inputBuffer = ""
		}
	}
	return m, nil
}

func (m Model) View() string {
	s := "📝 Task Manager\n\n"
	if m.addingTask {
		s += "Add new task: " + m.inputBuffer + "_\n(Entrée pour valider, Échap pour annuler)"
		return lipgloss.NewStyle().Padding(1, 2).Render(s)
	}
	for i, task := range m.tasks {
		cursor := " "
		if m.cursor == i {
			cursor = ">"
		}
		checked := " "
		if _, ok := m.selected[i]; ok {
			checked = "x"
		}
		status := "[ ]"
		if task.Completed {
			status = "[✓]"
		}
		s += fmt.Sprintf("%s [%s] %s %s\n", cursor, checked, status, task.Title)
	}
	s += "\nEntrée: marquer terminé • a: ajouter tâche • q: quitter • ↑/↓: naviguer"
	return lipgloss.NewStyle().Padding(1, 2).Render(s)
}

func main() {
	tasks := []Task{
		{"Learn Go", "Study Go programming", false},
		{"Build API", "Create REST API", true},
		{"Write tests", "Add unit tests", false},
	}

	m := Model{
		tasks:    tasks,
		selected: make(map[int]struct{}),
	}

	p := tea.NewProgram(m)
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error: %v", err)
		os.Exit(1)
	}
}
