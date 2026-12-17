package redisstorage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/gomodule/redigo/redis"

	"github.com/Sssanchous/ticket-system/ticket/internal/models"
)

type TicketCache struct {
	pool *redis.Pool
}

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

func (cache TicketCache) Close() error {
	return cache.pool.Close()
}

func ticketKey(ticketID int64) string {
	return "tickets:" + strconv.FormatInt(ticketID, 10)
}

func (cache TicketCache) GetCachedTicket(ctx context.Context, ticketID int64) (models.Ticket, bool, error) {
	connection, err := cache.pool.GetContext(ctx)
	if err != nil {
		return models.Ticket{}, false, err
	}
	defer connection.Close()

	data, err := redis.Bytes(redis.DoContext(connection, ctx, "GET", ticketKey(ticketID)))
	if errors.Is(err, redis.ErrNil) {
		return models.Ticket{}, false, nil
	}
	if err != nil {
		return models.Ticket{}, false, err
	}

	var ticket models.Ticket
	if err := json.Unmarshal(data, &ticket); err != nil {
		return models.Ticket{}, false, err
	}
	if ticket.ID != ticketID {
		return models.Ticket{}, false, fmt.Errorf("cached ticket %d has id %d", ticketID, ticket.ID)
	}
	return ticket, true, nil
}

func (cache TicketCache) CacheTicket(ctx context.Context, ticket models.Ticket) error {
	data, err := json.Marshal(ticket)
	if err != nil {
		return err
	}

	connection, err := cache.pool.GetContext(ctx)
	if err != nil {
		return err
	}
	defer connection.Close()

	_, err = redis.DoContext(connection, ctx, "SET", ticketKey(ticket.ID), data, "EX", 60)
	return err
}
