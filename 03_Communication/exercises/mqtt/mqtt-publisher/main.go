package main

import (
	"fmt"
	"log"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

const (
	basicTopic = "shop/message"
)

func main() {
	broker := "tcp://ds-exercise-01.netd.cs.tu-dresden.de:31883"

	client := mqtt.NewClient(mqtt.NewClientOptions().
		AddBroker(broker).
		SetClientID(fmt.Sprintf("ds-onlineshop-student-publisher-%d", time.Now().UnixNano())).
		SetAutoReconnect(true))
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		log.Fatalf("connect to MQTT broker %s: %v", broker, token.Error())
	}
	defer client.Disconnect(250)

	// Task 1: a basic message that the subscriber can display.
	publish(client, basicTopic, "Hello from the online shop MQTT publisher.", false)

	// Task 2: extend this publisher with product availability updates for
	// three German regions. Choose and use a consistent topic hierarchy.
	// TODO: publish one product availability message for each region.
}

func publish(client mqtt.Client, topic, payload string, retained bool) {
	token := client.Publish(topic, 1, retained, payload)
	token.Wait()
	if token.Error() != nil {
		log.Fatalf("publish to %s: %v", topic, token.Error())
	}
	fmt.Printf("Published to %s: %s", topic, payload)
	if retained {
		fmt.Print(" (retained)")
	}
	fmt.Println()
}
