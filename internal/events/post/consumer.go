package post

import (
	"context"
	"github.com/yexuzz/coinhub-web/internal/repository"
	"github.com/yexuzz/coinhub-web/pkg/logger"
	"time"

	"github.com/IBM/sarama"
	"github.com/yexuzz/coinhub-web/pkg/saramax"
)

type PostReadEventConsumer struct {
	client   sarama.Client
	intrRepo repository.InteractiveRepository
	logger   logger.Logger
}

func NewKafkaConsumer(client sarama.Client, intrRepo repository.InteractiveRepository, logger logger.Logger) *PostReadEventConsumer {
	return &PostReadEventConsumer{
		client:   client,
		intrRepo: intrRepo,
		logger:   logger,
	}
}

func (k *PostReadEventConsumer) Start() error {
	cg, err := sarama.NewConsumerGroupFromClient("interactive", k.client)
	if err != nil {
		return err
	}

	go func() {
		err = cg.Consume(context.Background(), []string{"post_read"},
			saramax.NewHandler[ReadEvent](k.logger, k.Consume),
		)
	}()
	return err
}

func (k *PostReadEventConsumer) Consume(msg *sarama.ConsumerMessage, evt ReadEvent) error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	return k.intrRepo.IncrReadCount(ctx, "post", evt.PostID)
}
