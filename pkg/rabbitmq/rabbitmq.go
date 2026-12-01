package rabbitmq

import (
	"os"

	amqp "github.com/rabbitmq/amqp091-go"
)

func OpenChannel() (*amqp.Channel, error) {
	url := os.Getenv("RABBITMQ_URL")
	if url == "" {
		url = "amqp://guest:guest@localhost:5672/"
	}
	conn, err := amqp.Dial(url)
	if err != nil{
		return nil, err
	}
	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}
	return ch, nil
}

func Consume(ch *amqp.Channel, out chan amqp.Delivery) error{
	msgs, err := ch.Consume(
		"order", //nome do canal criado no RabbitMQ
		"go-consumer",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil{
		return err
	}

	for msg := range msgs {
		out <- msg //as msgs que eu estou recebendo do rabbitmq e a msg eu estou publicando no canal chamado out
	}
	return nil
}