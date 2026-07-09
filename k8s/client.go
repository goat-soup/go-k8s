package k8s

import (
	cfg "goat-soup/go-k8s/config"
	"log"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

type Client struct {
	ClientSet kubernetes.Interface
}

/*
	         NewClient()
	              |
	              |
	       restConfig()
	              |
	+-------------+--------------+
	|             |              |
	|             |              |

指定kubeconfig   Pod里面运行    本地开发环境

	|             |              |
	|             |              |

~/.kube/config   ServiceAccount   ~/.kube/config

	|             |              |
	+-------------+--------------+
	              |
	       rest.Config
	              |
	              |
	 kubernetes.NewForConfig()
	              |
	              |
	       Clientset
	              |
	              |
	   操作Kubernetes API
*/

func NewClient(conf *cfg.Config) *Client {
	// 连接kubernetes api server的配置
	restCfg, err := restConfig(conf)
	if err != nil {
		log.Fatalf("failed to create rest config: %v", err)
	}
	cs, err := kubernetes.NewForConfig(restCfg)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	return &Client{
		ClientSet: cs,
	}
}

func restConfig(cfg *cfg.Config) (*rest.Config, error) {
	// 本地存在
	if cfg.KubeConfig != "" {
		return clientcmd.BuildConfigFromFlags("", cfg.KubeConfig)
	}
	// 在集群内
	if cs, err := rest.InClusterConfig(); err == nil {
		return cs, nil
	}
	// 使用默认位置
	return clientcmd.BuildConfigFromFlags("", clientcmd.RecommendedHomeFile)
}
