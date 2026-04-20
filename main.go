package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/evertras/bubble-table/table"
)

// Определим ключи для столбцов
const (
	colKeyID    = "id"
	colKeyName  = "name"
	colKeyEmail = "email"
	colKeyRole  = "role"
)

// model хранит всё состояние приложения.
type model struct {
	tableModel table.Model

	// Данные, которыми мы управляем
	rowsData []map[string]interface{}

	// Координаты курсора (выбранной ячейки)
	cursorRow int
	cursorCol int

	// Индексы столбцов для удобства (в том же порядке, что и в таблице)
	columnKeys []string
}

// NewModel создает начальную модель.
func NewModel() model {
	// Определяем столбцы
	columns := []table.Column{
		table.NewColumn(colKeyID, "ID", 5),
		table.NewColumn(colKeyName, "Имя", 15),
		table.NewColumn(colKeyEmail, "Email", 25),
		table.NewColumn(colKeyRole, "Роль", 12),
	}

	// Исходные данные для таблицы
	rawData := []map[string]interface{}{
		{colKeyID: "1", colKeyName: "Анна", colKeyEmail: "anna@example.com", colKeyRole: "Admin"},
		{colKeyID: "2", colKeyName: "Борис", colKeyEmail: "boris@example.com", colKeyRole: "User"},
		{colKeyID: "3", colKeyName: "Виктор", colKeyEmail: "victor@example.com", colKeyRole: "Editor"},
	}

	m := model{
		rowsData:   rawData,
		cursorRow:  0,
		cursorCol:  0,
		columnKeys: []string{colKeyID, colKeyName, colKeyEmail, colKeyRole},
	}

	// Создаем таблицу с базовыми настройками
	m.tableModel = table.New(columns).
		Focused(true).
		SelectableRows(false). // Мы управляем выделением сами
		WithPageSize(len(rawData)).
		HeaderStyle(lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("12")))

	// Первоначальное построение строк с подсветкой
	m.rebuildRows()

	return m
}

// rebuildRows перестраивает строки таблицы, применяя стиль к выбранной ячейке.
func (m *model) rebuildRows() {
	newRows := make([]table.Row, len(m.rowsData))

	for rowIdx, rowData := range m.rowsData {
		rowMap := make(table.RowData)
		for colIdx, key := range m.columnKeys {
			value := rowData[key]

			// Если это выбранная ячейка — применяем стиль
			if rowIdx == m.cursorRow && colIdx == m.cursorCol {
				styledCell := table.NewStyledCell(value,
					lipgloss.NewStyle().
						Background(lipgloss.Color("57")).  // Фиолетовый фон
						Foreground(lipgloss.Color("229")), // Светлый текст
				)
				rowMap[key] = styledCell
			} else {
				rowMap[key] = value
			}
		}
		newRows[rowIdx] = table.NewRow(rowMap)
	}

	m.tableModel = m.tableModel.WithRows(newRows)
}

// Init — стартовая команда.
func (m model) Init() tea.Cmd {
	return nil
}

// Update обрабатывает сообщения и обновляет модель.
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit

		case "up", "k":
			if m.cursorRow > 0 {
				m.cursorRow--
				m.rebuildRows()
			}
		case "down", "j":
			if m.cursorRow < len(m.rowsData)-1 {
				m.cursorRow++
				m.rebuildRows()
			}
		case "left", "h":
			if m.cursorCol > 0 {
				m.cursorCol--
				m.rebuildRows()
			}
		case "right", "l":
			if m.cursorCol < len(m.columnKeys)-1 {
				m.cursorCol++
				m.rebuildRows()
			}
		}
	}

	// Обновляем таблицу (это нужно для корректной работы скролла и т.п.)
	m.tableModel, cmd = m.tableModel.Update(msg)
	return m, cmd
}

// View рендерит интерфейс.
func (m model) View() string {
	tableView := m.tableModel.View()

	help := lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Render(
		"↑/↓/←/→: навигация • q: выход",
	)

	cursorInfo := lipgloss.NewStyle().Foreground(lipgloss.Color("86")).Render(
		fmt.Sprintf("Выбрано: Строка %d, Столбец %d", m.cursorRow+1, m.cursorCol+1),
	)

	return lipgloss.JoinVertical(lipgloss.Left,
		tableView,
		"",
		cursorInfo,
		help,
	)
}

func main() {
	p := tea.NewProgram(NewModel())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Ошибка при запуске: %v\n", err)
		os.Exit(1)
	}
}
