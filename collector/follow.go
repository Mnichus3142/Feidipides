package collector

import (
	"bufio"
	"context"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/Mnichus3142/Feidipides/levelParser"
	"github.com/moby/moby/api/pkg/stdcopy"
	"github.com/moby/moby/client"
)

type LogEvent struct {
	Time        time.Time
	ContainerID string
	Name        string
	Stream      string
	Level       string
	Message     string
}

func FollowLogs(ctx context.Context, cli *client.Client, id, name string, out chan<- LogEvent) error {
	logs, err := cli.ContainerLogs(ctx, id, client.ContainerLogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Follow:     true,
		Timestamps: true,
		Tail:       "10",
	})
	if err != nil {
		return err
	}
	defer logs.Close()

	stdoutR, stdoutW := io.Pipe()
	stderrR, stderrW := io.Pipe()

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		scanStream(ctx, stdoutR, id, name, "stdout", out)
	}()
	go func() {
		defer wg.Done()
		scanStream(ctx, stderrR, id, name, "stderr", out)
	}()

	copyErr := make(chan error, 1)
	go func() {
		_, err := stdcopy.StdCopy(stdoutW, stderrW, logs)
		_ = stdoutW.Close()
		_ = stderrW.Close()
		copyErr <- err
	}()

	select {
	case <-ctx.Done():
		_ = logs.Close()
		wg.Wait()
		<-copyErr
		return ctx.Err()
	case err := <-copyErr:
		wg.Wait()
		if err == nil || ctx.Err() != nil {
			return ctx.Err()
		}
		return err
	}
}

func scanStream(ctx context.Context, r io.Reader, id, name, stream string, out chan<- LogEvent) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	for scanner.Scan() {
		if ctx.Err() != nil {
			return
		}

		ts, message := splitTimestamp(scanner.Text())
		event := LogEvent{
			Time:        ts,
			ContainerID: id,
			Name:        name,
			Stream:      stream,
			Level:       levelParser.LevelParser(message),
			Message:     message,
		}

		select {
		case <-ctx.Done():
			return
		case out <- event:
		}
	}
}

func splitTimestamp(line string) (time.Time, string) {
	space := strings.IndexByte(line, ' ')
	if space <= 0 {
		return time.Now().UTC(), line
	}

	ts, err := time.Parse(time.RFC3339Nano, line[:space])
	if err != nil {
		return time.Now().UTC(), line
	}
	return ts, line[space+1:]
}
