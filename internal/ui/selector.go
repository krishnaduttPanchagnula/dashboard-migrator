package ui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

type model struct {
	choices  []string         // items on the to-do list
	cursor   int              // which to-do list item our cursor is pointing at
	selected map[int]struct{} // which to-do items are selected
	done     bool
}

func initialModel(choices []string) model {
	return model{
		choices:  choices,
		selected: make(map[int]struct{}),
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}
		case "enter", " ":
			_, ok := m.selected[m.cursor]
			if ok {
				delete(m.selected, m.cursor)
			} else {
				m.selected[m.cursor] = struct{}{}
			}
		case "a": // Select all
			if len(m.selected) == len(m.choices) {
				m.selected = make(map[int]struct{})
			} else {
				for i := range m.choices {
					m.selected[i] = struct{}{}
				}
			}
		case "d": // Done selecting
			m.done = true
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() string {
	if len(m.choices) == 0 {
		return "No items to select.\n"
	}

	s := "Select dashboards to migrate (Press 'space' or 'enter' to select, 'a' to select all, 'd' when done, 'q' to quit):\n\n"

	for i, choice := range m.choices {
		cursor := " "
		if m.cursor == i {
			cursor = ">"
		}

		checked := " "
		if _, ok := m.selected[i]; ok {
			checked = "x"
		}

		s += fmt.Sprintf("%s [%s] %s\n", cursor, checked, choice)
	}

	s += "\n"
	return s
}

func SelectItems(items []string) ([]string, error) {
	if len(items) == 0 {
		return nil, nil
	}

	m := initialModel(items)
	p := tea.NewProgram(m)

	result, err := p.Run()
	if err != nil {
		return nil, err
	}

	finalModel := result.(model)
	if !finalModel.done {
		return nil, fmt.Errorf("selection cancelled")
	}

	var selected []string
	for i := range finalModel.selected {
		selected = append(selected, finalModel.choices[i])
	}

	return selected, nil
}
