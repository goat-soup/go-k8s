package k8s

import (
	"context"
	"fmt"
	"log"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type PodInfo struct {
	Name   string
	Status string
	Age    string
	IP     string
}

func ListPods(ctx context.Context, client *Client) {
	list, err := client.ClientSet.CoreV1().Pods("default").List(ctx, metav1.ListOptions{})
	if err != nil {
		log.Fatalf("failed to list pods: %v", err)
	}
	podInfos := make([]PodInfo, len(list.Items))
	for i := range list.Items {
		pod := &list.Items[i]
		podInfos = append(podInfos, PodInfo{
			Name:   pod.Name,
			Status: string(pod.Status.Phase),
			Age:    time.Since(pod.CreationTimestamp.Time).String(),
			IP:     pod.Status.PodIP,
		})
	}

	fmt.Printf("| %-40s | %-10s | %-10s | %-15s |\n", "NAME", "STATUS", "AGE", "IP")
	for _, podInfo := range podInfos {
		fmt.Printf("| %-40s | %-10s | %-10s | %-15s |\n", podInfo.Name, podInfo.Status, podInfo.Age, podInfo.IP)
	}
}
