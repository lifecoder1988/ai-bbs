// 事件总线。v1 内存订阅 + 结构化日志输出;v1.1 接 Kafka/NATS。
package events

import (
	"context"
	"log/slog"
	"sync"
)

type Event struct {
	Name    string
	Payload map[string]any
}

type Handler func(ctx context.Context, ev Event)

type Bus struct {
	mu       sync.RWMutex
	handlers map[string][]Handler
	logger   *slog.Logger
}

func New(logger *slog.Logger) *Bus {
	return &Bus{handlers: map[string][]Handler{}, logger: logger}
}

func (b *Bus) Subscribe(name string, h Handler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers[name] = append(b.handlers[name], h)
}

// Publish 同步派发到订阅者,顺序、出错只记日志不阻断。
func (b *Bus) Publish(ctx context.Context, name string, payload map[string]any) {
	b.mu.RLock()
	hs := b.handlers[name]
	b.mu.RUnlock()
	b.logger.InfoContext(ctx, "event_published", slog.String("event", name), slog.Any("payload", payload))
	for _, h := range hs {
		func() {
			defer func() {
				if p := recover(); p != nil {
					b.logger.ErrorContext(ctx, "event_handler_panic", slog.String("event", name), slog.Any("panic", p))
				}
			}()
			h(ctx, Event{Name: name, Payload: payload})
		}()
	}
}
