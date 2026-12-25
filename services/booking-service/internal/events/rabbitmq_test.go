package events

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"sync/atomic"
	"testing"
	"time"
)

func TestNewMenolakURLSalah(t *testing.T) {
	if _, err := New("http://localhost"); err == nil {
		t.Fatal("URL non-amqp harus ditolak")
	}
}

// Butuh RabbitMQ: RABBITMQ_TEST_URL=amqp://user:pass@localhost:5672/ go test ./internal/events
func TestPublishConsume(t *testing.T) {
	url := os.Getenv("RABBITMQ_TEST_URL")
	if url == "" {
		t.Skip("RABBITMQ_TEST_URL kosong")
	}
	c, err := New(url)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	queue := "test-" + time.Now().Format("150405.000000")
	okType, badType := queue+".ok", queue+".bad"
	defer func() {
		conn, ch, err := c.open()
		if err != nil {
			return
		}
		defer conn.Close()
		_, _ = ch.QueueDelete(queue, false, false, false)
		_, _ = ch.QueueDelete(queue+".failed", false, false, false)
	}()

	got := make(chan Event, 1)
	var tries atomic.Int32
	go c.Consume(ctx, queue, []string{okType, badType}, func(_ context.Context, e Event) error {
		if e.Type == badType {
			tries.Add(1)
			return errors.New("sengaja gagal")
		}
		got <- e
		return nil
	})
	time.Sleep(time.Second) // tunggu queue terikat

	for _, typ := range []string{badType, okType} {
		if err := c.Publish(ctx, typ, map[string]int{"n": 7}); err != nil {
			t.Fatal(err)
		}
	}
	select {
	case e := <-got:
		var data map[string]int
		if json.Unmarshal(e.Data, &data) != nil || data["n"] != 7 || e.ID == "" {
			t.Fatalf("isi event salah: %+v", e)
		}
	case <-ctx.Done():
		t.Fatal("event tidak diterima")
	}

	conn, ch, err := c.open()
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	for ctx.Err() == nil {
		if _, ok, _ := ch.Get(queue+".failed", true); ok {
			if n := tries.Load(); n != 2 {
				t.Fatalf("handler gagal harus dicoba 2 kali, dapat %d", n)
			}
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatal("pesan gagal tidak masuk queue .failed")
}
