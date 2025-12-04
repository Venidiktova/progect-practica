package service

import (
	"encoding/json"
	"fmt"
	"io"
	"mycluster/pkg/models"
	"net/http"
	"sync"
	"time"
)

type Controller struct {
	agents      []string
	lastKnown   map[string]models.ReplicaInfo
	targetCount int
	mu          sync.Mutex
	httpClient  *http.Client
}

func NewController(agents []string, target int) *Controller {
	return &Controller{
		agents:      agents,
		targetCount: target,
		lastKnown:   make(map[string]models.ReplicaInfo),
		httpClient:  &http.Client{Timeout: 2 * time.Second},
	}
}

func (c *Controller) PollOnce() {
	discovered := make(map[string]models.ReplicaInfo)
	for _, agentAddr := range c.agents {
		url := fmt.Sprintf("http://%s/list", agentAddr)
		resp, err := c.httpClient.Get(url)
		if err != nil {
			continue
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			continue
		}

		var items []models.ReplicaInfo
		if err := json.Unmarshal(body, &items); err != nil {
			continue
		}
		for i := range items {
			items[i].Agent = agentAddr
			discovered[items[i].ID] = items[i]
		}
	}

	c.mu.Lock()
	c.lastKnown = discovered
	c.mu.Unlock()
}

func (c *Controller) agentLoad() map[string]int {
	c.mu.Lock()
	defer c.mu.Unlock()
	loads := make(map[string]int)
	for _, agentAddr := range c.agents {
		loads[agentAddr] = 0
	}
	for _, replica := range c.lastKnown {
		loads[replica.Agent]++
	}
	return loads
}

func (c *Controller) pickAgent() string {
	loads := c.agentLoad()
	leastLoadedAgent := ""
	minLoad := 1<<31 - 1
	for _, agentAddr := range c.agents {
		if loads[agentAddr] < minLoad {
			minLoad = loads[agentAddr]
			leastLoadedAgent = agentAddr
		}
	}
	return leastLoadedAgent
}

func (c *Controller) startReplicas(count int) {
	for i := 0; i < count; i++ {
		agentAddr := c.pickAgent()
		resp, err := c.httpClient.Post("http://"+agentAddr+"/start", "application/json", nil)
		if err == nil && resp != nil {
			resp.Body.Close()
		}
	}
}

func (c *Controller) stopReplicas(count int) {
	c.mu.Lock()
	replicaList := make([]models.ReplicaInfo, 0, len(c.lastKnown))
	for _, replica := range c.lastKnown {
		replicaList = append(replicaList, replica)
	}
	c.mu.Unlock()

	for i := 0; i < count && i < len(replicaList); i++ {
		replica := replicaList[i]
		url := fmt.Sprintf("http://%s/stop?id=%s", replica.Agent, replica.ID)
		resp, err := c.httpClient.Post(url, "", nil)
		if err == nil && resp != nil {
			resp.Body.Close()
		}
	}
}

func (c *Controller) Reconcile() {
	c.mu.Lock()
	currentCount := len(c.lastKnown)
	desiredCount := c.targetCount
	c.mu.Unlock()

	if currentCount < desiredCount {
		c.startReplicas(desiredCount - currentCount)
	} else if currentCount > desiredCount {
		c.stopReplicas(currentCount - desiredCount)
	}
}

func (c *Controller) GetStatus() map[string]models.ReplicaInfo {
	c.mu.Lock()
	defer c.mu.Unlock()
	result := make(map[string]models.ReplicaInfo, len(c.lastKnown))
	for k, v := range c.lastKnown {
		result[k] = v
	}
	return result
}

func (c *Controller) SetTargetCount(count int) {
	c.mu.Lock()
	c.targetCount = count
	c.mu.Unlock()
}
