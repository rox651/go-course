package utils

import (
	"time"
	"fmt"
	"os"
	"syscall"
 	"text/tabwriter"
	"encoding/csv"
	"github.com/mergestat/timediff"
	"strconv"
	"todolist/models"
)


func LoadFile(filepath string) (*os.File, error) {
	f, err := os.OpenFile(filepath, os.O_RDWR|os.O_CREATE, os.ModePerm)
	if err != nil {
		return nil, fmt.Errorf("failed to open file for reading")
	}

  // Exclusive lock obtained on the file descriptor
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		_ = f.Close()
		return nil, err
	}

	return f, nil
}

func CloseFile(f *os.File) error {
	syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
	return f.Close()
}

func InitTabWriter() *tabwriter.Writer{
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 1, ' ', 0)
	return w
}

func ReadFile(file *os.File) ([][]string, error) {
	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1

 	data, err := reader.ReadAll()

 	if err != nil {
    return nil, err
  }

	return data, nil
}



func LoadTodos(fileName string) ([]models.Todo, error) {
	file, err := LoadFile(fileName)
	if err != nil {
		return nil, err
	}
	defer CloseFile(file)

	rows, err := ReadFile(file)
	if err != nil {
		return nil, err
	}

	var todos []models.Todo
	for i, row := range rows {
		if i == 0 {
			continue
		}

		id, _ := strconv.Atoi(row[0])
		isComplete, _ := strconv.ParseBool(row[3])

		todos = append(todos, models.Todo{
			ID:          id,
			Description: row[1],
			CreatedAt:   row[2],
			IsComplete:  isComplete,
		})
	}
	return todos, nil
}

func SaveTodos(fileName string, todos []models.Todo) error {
	file, err := os.Create(fileName)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	writer.Write([]string{"id", "description", "created_at", "is_complete"})

	for _, t := range todos {
		writer.Write([]string{
			strconv.Itoa(t.ID),
			t.Description,
			t.CreatedAt,
			strconv.FormatBool(t.IsComplete),
		})
	}

	writer.Flush()
	return writer.Error()
}


func GetCurrentTime() string {
  return time.Now().Format(time.RFC3339)
}

func GetRemaningTimeInfo(date string) (string, error){
	parseTime, err := time.Parse(time.RFC3339, date)

	if err != nil {
    return "Invalid date", err
  }

	return timediff.TimeDiff(parseTime), nil
}




