#!/bin/bash

# Docker Swarm Demo Commands
# This script demonstrates common Docker Swarm operations

echo "=== Docker Swarm Demo Commands ==="

# 1. Initialize Swarm (run on manager node)
echo "1. Initialize Docker Swarm:"
echo "docker swarm init --advertise-addr <MANAGER-IP>"
echo ""

# 2. Get join tokens
echo "2. Get join tokens:"
echo "docker swarm join-token worker"
echo "docker swarm join-token manager"
echo ""

# 3. Join worker nodes
echo "3. Join worker nodes (run on worker nodes):"
echo "docker swarm join --token <WORKER-TOKEN> <MANAGER-IP>:2377"
echo ""

# 4. Build and deploy the stack
echo "4. Build and deploy the demo stack:"
echo "docker build -t swarm-demo ."
echo "docker stack deploy -c docker-compose.yml demo-stack"
echo ""

# 5. List services
echo "5. List services:"
echo "docker service ls"
echo ""

# 6. Inspect service
echo "6. Inspect service:"
echo "docker service inspect demo-stack_demo-service"
echo ""

# 7. Scale service
echo "7. Scale service:"
echo "docker service scale demo-stack_demo-service=5"
echo ""

# 8. Update service
echo "8. Update service:"
echo "docker service update --image swarm-demo:v2 demo-stack_demo-service"
echo ""

# 9. View service logs
echo "9. View service logs:"
echo "docker service logs demo-stack_demo-service"
echo ""

# 10. Remove stack
echo "10. Remove stack:"
echo "docker stack rm demo-stack"
echo ""

# 11. Leave swarm
echo "11. Leave swarm:"
echo "docker swarm leave --force"
echo ""

echo "=== Test the deployment ==="
echo "curl http://localhost:8080"
echo "curl http://localhost:8080/info"
echo "curl http://localhost:8080/health"