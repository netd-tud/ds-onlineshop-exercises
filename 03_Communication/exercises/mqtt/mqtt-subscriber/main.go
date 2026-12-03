package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// Task 1 topic. Change this subscription as needed for Tasks 2 and 3.
const subscriptionTopic = "shop/message"

func main() {
	secondSubscriber := flag.Bool("second", false, "run the all-regions subscriber (implement for Task 2)")
	flag.Parse()
	topic := subscriptionTopic
	if *secondSubscriber {
		// TODO: implement the all-regions subscriber for Task 2
		return
	}

	broker := "tcp://ds-exercise-01.netd.cs.tu-dresden.de:31883"

	client := mqtt.NewClient(mqtt.NewClientOptions().
		AddBroker(broker).
		SetClientID(fmt.Sprintf("ds-onlineshop-student-subscriber-%d", time.Now().UnixNano())).
		SetDefaultPublishHandler(func(_ mqtt.Client, message mqtt.Message) {
			fmt.Printf("Received on %s: %s\n", message.Topic(), strings.TrimSpace(string(message.Payload())))
		}))
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		log.Fatalf("connect to MQTT broker %s: %v", broker, token.Error())
	}
	defer client.Disconnect(250)

	if token := client.Subscribe(topic, 1, nil); token.Wait() && token.Error() != nil {
		log.Fatalf("subscribe to %s: %v", topic, token.Error())
	}
	fmt.Printf("Subscribed to %s. Press Ctrl-C to stop.\n", topic)

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	<-signals
}
