package redisstorage

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/gomodule/redigo/redis"

	"ticket-system/internal/models"
)

// если ключа нет, ожидаем пустой результат без ошибки
func TestGetCachedTicketReturnsMissForAbsentKey(test *testing.T) {
	cache := testTicketCache(test, &redisReply{})
	_, found, err := cache.GetCachedTicket(test.Context(), 42)
	if found || err != nil {
		test.Fatalf("found = %v, error = %v", found, err)
	}
}

// проверяем ключ команды GET и данные заявки из JSON
func TestGetCachedTicketReadsRequestedID(test *testing.T) {
	connection := &redisReply{reply: []byte(`{"id":42,"status":"closed"}`)}
	cache := testTicketCache(test, connection)
	ticket, found, err := cache.GetCachedTicket(test.Context(), 42)
	if err != nil || !found || ticket.ID != 42 || ticket.Status != models.StatusClosed {
		test.Fatalf("ticket = %+v, found = %v, error = %v", ticket, found, err)
	}
	if connection.command != "GET" || len(connection.args) != 1 || connection.args[0] != "tickets:42" {
		test.Fatalf("Redis command = %s %v", connection.command, connection.args)
	}
}

// отклоняем повреждённый JSON и заявку с чужим ID
func TestGetCachedTicketRejectsCorruptValue(test *testing.T) {
	for _, value := range []string{"not JSON", `{"id":123}`} {
		cache := testTicketCache(test, &redisReply{reply: []byte(value)})
		_, found, err := cache.GetCachedTicket(test.Context(), 42)
		if found || err == nil {
			test.Errorf("value %q: found = %v, error = %v", value, found, err)
		}
	}
}

// проверяем, что при сбое команды GET получаем ошибку Redis
func TestGetCachedTicketReportsRedisError(test *testing.T) {
	redisErr := errors.New("GET failed")
	cache := testTicketCache(test, &redisReply{err: redisErr})
	_, found, err := cache.GetCachedTicket(test.Context(), 42)
	if found || !errors.Is(err, redisErr) {
		test.Fatalf("found = %v, error = %v", found, err)
	}
}

// проверяем, что команда SET сохраняет заявку на 60 секунд по нужному ключу
func TestCacheTicketWritesJSONWithExpiration(test *testing.T) {
	connection := &redisReply{reply: "OK"}
	cache := testTicketCache(test, connection)
	ticket := models.Ticket{ID: 42, Title: "Wi-Fi", Status: models.StatusClosed}
	if err := cache.CacheTicket(test.Context(), ticket); err != nil {
		test.Fatal(err)
	}
	args := connection.args
	if connection.command != "SET" || len(args) != 4 || args[0] != "tickets:42" || args[2] != "EX" || args[3] != 60 {
		test.Fatalf("Redis command = %s %v", connection.command, args)
	}
	// читаем JSON из команды SET и сравниваем с исходной заявкой
	var savedTicket models.Ticket
	if err := json.Unmarshal(args[1].([]byte), &savedTicket); err != nil || savedTicket != ticket {
		test.Fatalf("saved ticket = %+v, error = %v", savedTicket, err)
	}
}

// проверяем, что при сбое команды SET получаем ошибку Redis
func TestCacheTicketReportsRedisError(test *testing.T) {
	redisErr := errors.New("SET failed")
	cache := testTicketCache(test, &redisReply{err: redisErr})
	if err := cache.CacheTicket(test.Context(), models.Ticket{ID: 42}); !errors.Is(err, redisErr) {
		test.Fatalf("cache error = %v", err)
	}
}

// подставляем тестовое соединение в пул и закрываем пул после теста
func testTicketCache(test *testing.T, connection *redisReply) TicketCache {
	test.Helper()
	cache := NewTicketCache("redis:6379")
	cache.pool.DialContext = func(context.Context) (redis.Conn, error) { return connection, nil }
	test.Cleanup(func() { cache.Close() })
	return cache
}

// запоминаем команду и аргументы, а в ответ возвращаем заданные данные или ошибку
type redisReply struct {
	redis.Conn
	reply   any
	err     error
	command string
	args    []any
}

func (connection *redisReply) Close() error { return nil }
func (connection *redisReply) Err() error   { return nil }

func (connection *redisReply) Do(command string, args ...any) (any, error) {
	return connection.DoContext(context.Background(), command, args...)
}

func (connection *redisReply) DoContext(_ context.Context, command string, args ...any) (any, error) {
	// пропускаем пустую команду при возврате соединения в пул
	if command == "" {
		return nil, nil
	}
	connection.command = command
	connection.args = args
	return connection.reply, connection.err
}

func (connection *redisReply) ReceiveContext(context.Context) (any, error) {
	return nil, errors.New("unexpected Redis receive")
}
