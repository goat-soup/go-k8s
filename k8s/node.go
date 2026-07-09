package k8s

import (
	"context"
	"fmt"
	"log"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type NodeInfo struct {
	Name   string
	IP     string
	Status string
}

func ListNodes(ctx context.Context, client *Client) {
	list, err := client.ClientSet.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		log.Fatalf("failed to list nodes: %v", err)
	}
	nodeInfos := make([]NodeInfo, len(list.Items))
	for i := range list.Items {
		node := &list.Items[i]
		nodeInfos = append(nodeInfos, NodeInfo{
			Name:   node.Name,
			IP:     node.Status.Addresses[0].Address,
			Status: string(node.Status.Conditions[0].Type),
		})
	}
	fmt.Printf("| %-40s | %-10s | %-10s |\n", "NAME", "IP", "STATUS")
	for _, nodeInfo := range nodeInfos {
		fmt.Printf("| %-40s | %-10s | %-10s |\n", nodeInfo.Name, nodeInfo.IP, nodeInfo.Status)
	}
}
