package saver

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"go.soft.ClipSave/internal/clipboard"
	"go.soft.ClipSave/internal/storage"
)

const (
	// clipboardDelay — пауза между нажатием Ctrl+C и чтением буфера.
	clipboardDelay = 80 * time.Millisecond

	// maxNameAttempts ограничивает подбор свободного имени файла.
	maxNameAttempts = 1000

	// maxWriteAttempts — сколько раз пробовать записать файл. Вторая попытка
	// нужна, если папку удалили во время работы приложения.
	maxWriteAttempts = 2

	// fileMode — права на создаваемые файлы.
	fileMode = 0o644
)

type Saver struct {
	dir    string
	log    *log.Logger
	delay  time.Duration
	read   func() (string, bool, error)
	ensure func(dir string) error

	wake chan struct{}
	done chan struct{}

	mu      sync.Mutex
	pending int
	closed  bool
}

func New(dir string, logger *log.Logger) *Saver {
	return &Saver{
		dir:    dir,
		log:    logger,
		delay:  clipboardDelay,
		read:   clipboard.ReadText,
		ensure: storage.Ensure,
		wake:   make(chan struct{}, 1),
		done:   make(chan struct{}),
	}
}

func (s *Saver) Start() {
	go s.loop()
}

func (s *Saver) Trigger() {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.pending++
	s.mu.Unlock()

	select {
	case s.wake <- struct{}{}:
	default: // обработчик уже разбужен
	}
}

func (s *Saver) Stop() {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		<-s.done
		return
	}
	s.closed = true
	s.mu.Unlock()

	select {
	case s.wake <- struct{}{}:
	default:
	}

	<-s.done
}

func (s *Saver) loop() {
	defer close(s.done)

	for {
		s.mu.Lock()
		for s.pending == 0 && !s.closed {
			s.mu.Unlock()
			<-s.wake
			s.mu.Lock()
		}
		if s.pending == 0 {
			s.mu.Unlock()
			return
		}
		s.pending--
		s.mu.Unlock()

		s.saveOne()
	}
}

func (s *Saver) saveOne() {
	time.Sleep(s.delay)

	text, ok, err := s.read()
	if err != nil {
		s.log.Printf("не удалось прочитать буфер обмена: %v", err)
		return
	}
	if !ok {
		s.log.Print("буфер обмена пуст или содержит не текст — файл не создан")
		return
	}

	name, err := s.writeFile(text)
	if err != nil {
		s.log.Printf("не удалось сохранить текст: %v", err)
		return
	}

	s.log.Printf("сохранено: %s (%d байт)", name, len(text))
}

func (s *Saver) writeFile(text string) (string, error) {
	var lastErr error

	for attempt := 0; attempt < maxWriteAttempts; attempt++ {
		if err := s.ensureDir(); err != nil {
			lastErr = err
			continue
		}

		name, err := s.writeNew(text)
		if err == nil {
			return name, nil
		}
		lastErr = err

		// Имя занято — обработчик writeNew уже перебрал свободные варианты,
		// повтор не поможет.
		if errors.Is(err, fs.ErrExist) {
			break
		}
		s.log.Printf("запись не удалась (%v) — папка сохранения будет пересоздана", err)
	}

	return "", lastErr
}

func (s *Saver) ensureDir() error {
	if fi, err := os.Stat(s.dir); err == nil && fi.IsDir() {
		return nil
	}

	if err := s.ensure(s.dir); err != nil {
		return err
	}

	s.log.Printf("папка сохранения отсутствовала — пересоздана: %s", s.dir)
	return nil
}
.
func (s *Saver) writeNew(text string) (string, error) {
	now := time.Now()

	for attempt := 0; attempt < maxNameAttempts; attempt++ {
		name := fileName(now.Add(time.Duration(attempt) * time.Millisecond))
		path := filepath.Join(s.dir, name)

		if err := writeNewFile(path, text); err != nil {
			if errors.Is(err, fs.ErrExist) {
				continue
			}
			return "", fmt.Errorf("%s: %w", name, err)
		}

		return name, nil
	}

	return "", fmt.Errorf("не удалось подобрать свободное имя файла для %s", fileName(now))
}

func writeNewFile(path, text string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, fileMode)
	if err != nil {
		return err
	}

	_, werr := io.WriteString(f, text)
	cerr := f.Close()

	if werr != nil {
		return werr
	}
	return cerr
}

func fileName(t time.Time) string {
	return t.Format("2006-01-02_15-04-05") + fmt.Sprintf("-%03d.txt", t.Nanosecond()/int(time.Millisecond))
}
