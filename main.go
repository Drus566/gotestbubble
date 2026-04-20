package main

import (
	"fmt"
	"os"
	"strings"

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
	// cursorRow == -1 означает, что выбран заголовок
	cursorRow int
	cursorCol int

	// Индексы столбцов для удобства (в том же порядке, что и в таблице)
	columnKeys []string
	
	// Заголовки столбцов
	colHeaders []string

	// Фактические ширины столбцов (используются для расчёта кликов мыши)
	colWidths []int

	// Режим редактирования
	editMode bool
	// Буфер для редактирования
	editBuffer string
	// Флаг: редактируем ли мы заголовок
	editingHeader bool
	
	// Видимость шапки таблицы
	showHeader bool

	// Следующий ID для автоматической генерации
	nextID int

	// Настройки пагинации/скролла
	currentPageSize   int
	showPageSizeModal bool
	pageSizeOptions   []int
	pageSizeCursor    int
}

// calcMaxWidth вычисляет максимальную ширину текста в столбце (заголовок + данные)
func calcMaxWidth(key string, header string, data []map[string]interface{}) int {
	maxW := len([]rune(header))
	for _, row := range data {
		val := fmt.Sprintf("%v", row[key])
		w := len([]rune(val))
		if w > maxW {
			maxW = w
		}
	}
	return maxW + 2 // +2 для внутренних отступов
}

// updateColumns пересчитывает ширины столбцов на основе текущих данных и обновляет таблицу
func (m *model) updateColumns() {
	for i, key := range m.columnKeys {
		m.colWidths[i] = calcMaxWidth(key, m.colHeaders[i], m.rowsData)
	}
	
	columns := make([]table.Column, len(m.columnKeys))
	for i, key := range m.columnKeys {
		columns[i] = table.NewColumn(key, m.colHeaders[i], m.colWidths[i])
	}
	m.tableModel = m.tableModel.WithColumns(columns).WithHeaderVisibility(m.showHeader).WithPageSize(m.currentPageSize)
}

// NewModel создает начальную модель.
func NewModel() model {
	// Исходные данные для таблицы
	rawData := []map[string]interface{}{
		{colKeyID: "1", colKeyName: "Анна", colKeyEmail: "anna@example.com", colKeyRole: "Admin"},
		{colKeyID: "2", colKeyName: "Борис", colKeyEmail: "boris@example.com", colKeyRole: "User"},
		{colKeyID: "3", colKeyName: "Виктор", colKeyEmail: "victor@example.com", colKeyRole: "Editor"},
	}

	m := model{
		rowsData:      rawData,
		cursorRow:     0,
		cursorCol:     0,
		columnKeys:    []string{colKeyID, colKeyName, colKeyEmail, colKeyRole},
		colHeaders:    []string{"ID", "Имя", "Email", "Роль"},
		colWidths:     make([]int, 4),
		editMode:      false,
		editBuffer:    "",
		editingHeader: false,
		showHeader:    true,
		nextID:        len(rawData) + 1,
		currentPageSize: 3,
		pageSizeOptions: []int{3, 5, 10, 20, 50},
		pageSizeCursor:  0,
	}

	// Вычисляем начальные ширины
	for i, key := range m.columnKeys {
		m.colWidths[i] = calcMaxWidth(key, m.colHeaders[i], rawData)
	}
	
	columns := make([]table.Column, len(m.columnKeys))
	for i, key := range m.columnKeys {
		columns[i] = table.NewColumn(key, m.colHeaders[i], m.colWidths[i])
	}

	// Создаем таблицу с базовыми настройками
	m.tableModel = table.New(columns).
		Focused(true).
		SelectableRows(false). // Мы управляем выделением сами
		WithPageSize(m.currentPageSize).
		HeaderStyle(lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("12"))).
		WithHeaderVisibility(m.showHeader)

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

			// Если это выбранная ячейка (и мы не на заголовке)
			if rowIdx == m.cursorRow && colIdx == m.cursorCol && m.cursorRow != -1 {
				// В режиме редактирования показываем editBuffer с курсором, иначе значение
				displayValue := value
				if m.editMode && !m.editingHeader {
					displayValue = m.editBuffer + "█"
				}
				// Применяем стиль
				styledCell := table.NewStyledCell(displayValue,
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
		// Обработка модального окна выбора размера страницы
		if m.showPageSizeModal {
			switch msg.String() {
			case "up", "k":
				if m.pageSizeCursor > 0 {
					m.pageSizeCursor--
				}
			case "down", "j":
				if m.pageSizeCursor < len(m.pageSizeOptions)-1 {
					m.pageSizeCursor++
				}
			case "enter":
				m.currentPageSize = m.pageSizeOptions[m.pageSizeCursor]
				m.tableModel = m.tableModel.WithPageSize(m.currentPageSize)
				m.showPageSizeModal = false
			case "esc", "c":
				m.showPageSizeModal = false
			}
			return m, cmd
		}

		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit

		case "c":
			if !m.editMode {
				m.showPageSizeModal = true
				// Синхронизируем курсор с текущим размером
				for i, opt := range m.pageSizeOptions {
					if opt == m.currentPageSize {
						m.pageSizeCursor = i
						break
					}
				}
			}

		case "a":
			if !m.editMode {
				newRow := map[string]interface{}{
					colKeyID:    fmt.Sprintf("%d", m.nextID),
					colKeyName:  "Новое Имя",
					colKeyEmail: "new@example.com",
					colKeyRole:  "User",
				}
				m.rowsData = append(m.rowsData, newRow)
				m.nextID++
				m.updateColumns()
				m.rebuildRows()
			}

		case "enter":
			if !m.editMode {
				m.editMode = true
				if m.cursorRow == -1 {
					m.editingHeader = true
					m.editBuffer = m.colHeaders[m.cursorCol]
				} else {
					m.editingHeader = false
					key := m.columnKeys[m.cursorCol]
					currentValue := m.rowsData[m.cursorRow][key]
					m.editBuffer = fmt.Sprintf("%v", currentValue)
				}
			} else {
				if m.editingHeader {
					m.colHeaders[m.cursorCol] = m.editBuffer
					m.updateColumns()
				} else {
					key := m.columnKeys[m.cursorCol]
					m.rowsData[m.cursorRow][key] = m.editBuffer
					m.updateColumns()
				}
				m.editMode = false
				m.editingHeader = false
				m.editBuffer = ""
			}
			m.rebuildRows()
		case "esc":
			if m.editMode {
				m.editMode = false
				m.editingHeader = false
				m.editBuffer = ""
				m.rebuildRows()
			}
		case "up", "k":
			if !m.editMode && m.cursorRow > -1 {
				m.cursorRow--
				m.rebuildRows()
			}
		case "down", "j":
			if !m.editMode && m.cursorRow < len(m.rowsData)-1 {
				m.cursorRow++
				m.rebuildRows()
			}
		case "left", "h":
			if !m.editMode && m.cursorCol > 0 {
				m.cursorCol--
				m.rebuildRows()
			}
		case "right", "l":
			if !m.editMode && m.cursorCol < len(m.columnKeys)-1 {
				m.cursorCol++
				m.rebuildRows()
			}
		case "v":
			if !m.editMode {
				m.showHeader = !m.showHeader
				m.tableModel = m.tableModel.WithHeaderVisibility(m.showHeader)
				m.rebuildRows()
			}
		default:
			// В режиме редактирования обрабатываем ввод текста
			if m.editMode {
				switch msg.Type {
				case tea.KeyRunes:
					m.editBuffer += msg.String()
					m.rebuildRows()
				case tea.KeyBackspace:
					if len(m.editBuffer) > 0 {
						m.editBuffer = m.editBuffer[:len(m.editBuffer)-1]
						m.rebuildRows()
					}
				case tea.KeySpace:
					m.editBuffer += " "
					m.rebuildRows()
				}
			}
		}
	case tea.MouseMsg:
		// Закрываем модальное окно при клике мыши
		if m.showPageSizeModal {
			m.showPageSizeModal = false
			return m, cmd
		}

		// Обрабатываем клики левой кнопкой мыши
		if msg.Type == tea.MouseLeft {
			// Определяем строку: заголовок занимает Y=0,1. Разделитель Y=2. Данные Y>=3
			if msg.Y <= 1 {
				m.cursorRow = -1
			} else if msg.Y >= 3 && msg.Y < 3+len(m.rowsData) {
				m.cursorRow = msg.Y - 3
			}
			
			// Определяем столбец по X координате с использованием динамических ширин
			colWidths := m.colWidths
			x := msg.X
			colIdx := 0
			currentX := 2 // отступ слева (рамка + пробел)
			for i, w := range colWidths {
				if x < currentX+w+2 {
					colIdx = i
					break
				}
				currentX += w + 3 // ширина + правая рамка/отступ
			}
			if colIdx < len(m.columnKeys) {
				m.cursorCol = colIdx
			}
			
			// Переходим в режим редактирования при клике
			if !m.editMode {
				m.editMode = true
				if m.cursorRow == -1 {
					m.editingHeader = true
					m.editBuffer = m.colHeaders[m.cursorCol]
				} else {
					m.editingHeader = false
					key := m.columnKeys[m.cursorCol]
					currentValue := m.rowsData[m.cursorRow][key]
					m.editBuffer = fmt.Sprintf("%v", currentValue)
				}
			}
			m.rebuildRows()
		}
	}

	// Обновляем таблицу (это нужно для корректной работы скролла и внутренних состояний)
	m.tableModel, cmd = m.tableModel.Update(msg)
	
	return m, cmd
}

// View рендерит интерфейс.
func (m model) View() string {
	tableView := m.tableModel.View()

	helpText := "↑/↓/←/→: навигация • Enter: редактировать • v: скрыть/показать шапку • c: размер страницы • a: добавить строку • Esc: отмена • q: выход"
	if m.editMode {
		helpText = "Режим редактирования: введите текст • Enter: сохранить • Esc: отмена"
	}

	help := lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Render(helpText)

	cursorInfo := ""
	if m.cursorRow == -1 {
		cursorInfo = lipgloss.NewStyle().Foreground(lipgloss.Color("86")).Render(
			fmt.Sprintf("Выбрано: Заголовок, Столбец %d", m.cursorCol+1),
		)
	} else {
		cursorInfo = lipgloss.NewStyle().Foreground(lipgloss.Color("86")).Render(
			fmt.Sprintf("Выбрано: Строка %d, Столбец %d", m.cursorRow+1, m.cursorCol+1),
		)
	}

	editStatus := ""
	if m.editMode {
		target := "ячейки"
		if m.editingHeader {
			target = "заголовка"
		}
		editStatus = lipgloss.NewStyle().Foreground(lipgloss.Color("226")).Render(
			fmt.Sprintf("Режим редактирования %s активен", target),
		)
	}

	content := lipgloss.JoinVertical(lipgloss.Left,
		tableView,
		"",
		cursorInfo,
		editStatus,
	)

	// Рендер модального окна выбора количества строк
	if m.showPageSizeModal {
		var options []string
		for i, opt := range m.pageSizeOptions {
			label := fmt.Sprintf("%d строк", opt)
			if i == m.pageSizeCursor {
				label = "▸ " + label
			} else {
				label = "  " + label
			}
			options = append(options, label)
		}
		modalBox := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("63")).
			Padding(1, 2).
			Render(
				lipgloss.JoinVertical(lipgloss.Left,
					lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("63")).Render("Количество строк на странице:"),
					"",
					strings.Join(options, "\n"),
					"",
					lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Render("↑/↓: выбор • Enter: применить • Esc/c: закрыть"),
				),
			)
		content = lipgloss.JoinVertical(lipgloss.Left, content, "", modalBox)
	}

	return lipgloss.JoinVertical(lipgloss.Left, content, "", help)
}

func main() {
	p := tea.NewProgram(NewModel(), tea.WithMouseAllMotion())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Ошибка при запуске: %v\n", err)
		os.Exit(1)
	}
}
