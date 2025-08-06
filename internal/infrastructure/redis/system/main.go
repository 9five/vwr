package redis

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"waitingRoom/internal/domain/entity"
	"waitingRoom/internal/domain/repository"
	valueObject "waitingRoom/internal/domain/valueObject"

	"github.com/redis/go-redis/v9"
)

type redisSystemRepository struct {
	rdb                *redis.Client
	keysForDomainList  string
	keysForDomainCount string
}

func NewRedisSystemRepository(rdb *redis.Client) repository.SystemRepository {
	return &redisSystemRepository{
		rdb:                rdb,
		keysForDomainList:  "queueDomains",
		keysForDomainCount: "count",
	}
}

func (r *redisSystemRepository) getDomainSetup(qs *valueObject.QueueSetup, ds map[string]string) error {
	permittedNum, err := strconv.ParseInt(ds["PermittedNum"], 10, 64)
	if err != nil {
		return err
	}

	accessPerMinute, err := strconv.ParseInt(ds["AccessPerMinute"], 10, 64)
	if err != nil {
		return err
	}

	*qs = valueObject.QueueSetup{
		PermittedNum:    permittedNum,
		AccessPerMinute: accessPerMinute,
	}
	return nil
}

func (r *redisSystemRepository) AddDomain(ctx context.Context, qs *valueObject.QueueSetup) error {
	if _, err := r.rdb.SAdd(ctx, r.keysForDomainList, qs.Domain).Result(); err != nil {
		return err
	}

	if _, err := r.rdb.Set(ctx, fmt.Sprintf("%s_%s", qs.Domain, r.keysForDomainCount), 0, 0).Result(); err != nil {
		return err
	}

	if _, err := r.rdb.HSet(ctx, qs.Domain, map[string]any{"PermittedNum": qs.PermittedNum, "AccessPerMinute": qs.AccessPerMinute}).Result(); err != nil {
		return err
	}

	return nil
}

func (r *redisSystemRepository) DomainExists(ctx context.Context, domain string) (bool, error) {
	return r.rdb.SIsMember(ctx, r.keysForDomainList, domain).Result()
}

func (r *redisSystemRepository) GetSetup(ctx context.Context, domain string) (*valueObject.QueueSetup, error) {
	var result valueObject.QueueSetup
	if exist, err := r.DomainExists(ctx, domain); err != nil {
		return &result, err
	} else if !exist {
		return &result, errors.New("domain is not in service list")
	}

	if domainSetup, err := r.rdb.HGetAll(ctx, domain).Result(); err != nil {
		return &result, err
	} else {
		if err := r.getDomainSetup(&result, domainSetup); err != nil {
			return &result, err
		}
	}

	return &result, nil
}

func (r *redisSystemRepository) GetSetups(ctx context.Context) ([]*valueObject.QueueSetup, error) {
	var result []*valueObject.QueueSetup
	domainList, err := r.rdb.SMembers(ctx, r.keysForDomainList).Result()
	if err != nil {
		return result, err
	}

	for _, domain := range domainList {
		var qs valueObject.QueueSetup

		if domainSetup, err := r.rdb.HGetAll(ctx, domain).Result(); err != nil {
			return result, err
		} else {
			if err := r.getDomainSetup(&qs, domainSetup); err != nil {
				return result, err
			}
		}

		result = append(result, &qs)
	}

	return result, nil
}

func (r *redisSystemRepository) UpdateSetup(ctx context.Context, qs *valueObject.QueueSetup) error {
	if _, err := r.rdb.HSet(ctx, qs.Domain, map[string]any{"PermittedNum": qs.PermittedNum, "AccessPerMinute": qs.AccessPerMinute}).Result(); err != nil {
		return err
	}

	return nil
}

func (r *redisSystemRepository) RemoveDomain(ctx context.Context, domain string) error {
	if _, err := r.rdb.SRem(ctx, r.keysForDomainList, domain).Result(); err != nil {
		return err
	}

	if _, err := r.rdb.Del(ctx, fmt.Sprintf("%s_%s", domain, r.keysForDomainCount)).Result(); err != nil {
		return err
	}

	if _, err := r.rdb.Del(ctx, domain).Result(); err != nil {
		return err
	}

	return nil
}

func (r *redisSystemRepository) GetDomainCount(ctx context.Context, domain string) (int64, error) {
	counter, err := r.rdb.Get(ctx, fmt.Sprintf("%s_%s", domain, r.keysForDomainCount)).Result()
	if err != nil {
		return 0, err
	}

	result, err := strconv.ParseInt(counter, 10, 64)
	if err != nil {
		return 0, err
	}

	return result, nil
}

func (r *redisSystemRepository) DomainCountIncrement(ctx context.Context, domain string) error {
	_, err := r.rdb.Incr(ctx, fmt.Sprintf("%s_%s", domain, r.keysForDomainCount)).Result()
	return err
}

func (r *redisSystemRepository) DomainCountDecrement(ctx context.Context, domain string) error {
	_, err := r.rdb.Decr(ctx, fmt.Sprintf("%s_%s", domain, r.keysForDomainCount)).Result()
	return err
}

func (r *redisSystemRepository) GetDomain(ctx context.Context, domain string) (*entity.Domain, error) {
	setup, err := r.GetSetup(ctx, domain)
	if err != nil {
		return nil, err
	}

	counter, err := r.GetDomainCount(ctx, domain)
	if err != nil {
		return nil, err
	}

	return &entity.Domain{
		QueueSetup: *setup,
		Counter:    counter,
	}, nil
}
