package redisstorage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/gomodule/redigo/redis"

	"ticket-system/internal/models"
)

// кеш заявок использует пул соединений с Redis
type TicketCache struct {
	pool *redis.Pool
}

// настраиваем пул и ограничиваем время подключения, чтения и записи
func NewTicketCache(address string) TicketCache {
	pool := &redis.Pool{
		MaxIdle:     2,
		IdleTimeout: time.Minute,
		DialContext: func(ctx context.Context) (redis.Conn, error) {
			return redis.DialContext(ctx, "tcp", address,
				redis.DialConnectTimeout(time.Second),
				redis.DialReadTimeout(time.Second),
				redis.DialWriteTimeout(time.Second))
		},
	}
	return TicketCache{pool: pool}
}

// закрываем пул при остановке сервиса
func (cache TicketCache) Close() error {
	return cache.pool.Close()
}

// ищем заявку в Redis по её ID
func (cache TicketCache) GetCachedTicket(ctx context.Context, ticketID int64) (models.Ticket, bool, error) {
	connection, err := cache.pool.GetContext(ctx)
	if err != nil {
		return models.Ticket{}, false, err
	}
	defer connection.Close()

	// если ключа нет, возвращаем false без ошибки
	data, err := redis.Bytes(redis.DoContext(connection, ctx, "GET", ticketKey(ticketID)))
	if errors.Is(err, redis.ErrNil) {
		return models.Ticket{}, false, nil
	}
	if err != nil {
		return models.Ticket{}, false, err
	}

	// восстанавливаем заявку из JSON и сверяем её ID с запрошенным
	var ticket models.Ticket
	if err := json.Unmarshal(data, &ticket); err != nil {
		return models.Ticket{}, false, err
	}
	if ticket.ID != ticketID {
		return models.Ticket{}, false, fmt.Errorf("cached ticket %d has id %d", ticketID, ticket.ID)
	}
	return ticket, true, nil
}

// переводим заявку в JSON для записи в Redis
func (cache TicketCache) CacheTicket(ctx context.Context, ticket models.Ticket) error {
	data, err := json.Marshal(ticket)
	if err != nil {
		return err
	}

	// берём соединение из пула и возвращаем его при выходе из функции
	connection, err := cache.pool.GetContext(ctx)
	if err != nil {
		return err
	}
	defer connection.Close()

	// сохраняем заявку на 60 секунд, затем Redis удалит ключ
	_, err = redis.DoContext(connection, ctx, "SET", ticketKey(ticket.ID), data, "EX", 60)
	return err
}

// формируем ключ по ID заявки, например tickets:42
func ticketKey(ticketID int64) string {
	return "tickets:" + strconv.FormatInt(ticketID, 10)
}
