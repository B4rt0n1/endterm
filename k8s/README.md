# Kubernetes Manifests — SRE End-Term Project

## Prerequisites

- Docker Desktop with Kubernetes enabled **OR** minikube installed
- `kubectl` CLI installed
- Your Docker images built and pushed to Docker Hub

---

## Step 1 — Start Kubernetes

**Option A: Docker Desktop**
Settings → Kubernetes → Enable Kubernetes → Apply

**Option B: Minikube**
```bash
minikube start --memory=4096 --cpus=4
```

Verify it works:
```bash
kubectl cluster-info
kubectl get nodes
```

---

## Step 2 — Build and Push Your Docker Images

For each service, run (from the project root):
```bash
docker build -t your-dockerhub-username/auth-service:latest ./auth-service
docker build -t your-dockerhub-username/user-service:latest ./user-service
docker build -t your-dockerhub-username/product-service:latest ./product-service
docker build -t your-dockerhub-username/order-service:latest ./order-service
docker build -t your-dockerhub-username/payment-service:latest ./payment-service
docker build -t your-dockerhub-username/notification-service:latest ./notification-service
docker build -t your-dockerhub-username/frontend:latest ./frontend

docker push your-dockerhub-username/auth-service:latest
# ... repeat for each service
```

Then update the `image:` field in `03-microservices.yaml` with your actual username.

---

## Step 3 — Apply the Manifests (in order)

```bash
# 1. Create the namespace
kubectl apply -f 00-namespace.yaml

# 2. Create secrets
kubectl apply -f 01-secrets.yaml

# 3. Deploy infrastructure (databases, Redis, RabbitMQ)
kubectl apply -f 02-infra.yaml

# Wait for databases to be ready
kubectl get pods -n sre-app -w

# 4. Deploy microservices
kubectl apply -f 03-microservices.yaml

# 5. Deploy monitoring stack
kubectl apply -f 04-monitoring.yaml

# 6. Apply HPA (auto-scaling)
kubectl apply -f 05-hpa.yaml
```

Or apply everything at once:
```bash
kubectl apply -f . -n sre-app
```

---

## Step 4 — Verify Everything Is Running

```bash
# See all pods
kubectl get pods -n sre-app

# See all services and their ports
kubectl get services -n sre-app

# See deployments
kubectl get deployments -n sre-app

# Check HPA status
kubectl get hpa -n sre-app
```

All pods should show `Running` and `1/1` or `2/2` READY.

---

## Step 5 — Access the Services

| Service    | URL                          |
|------------|------------------------------|
| Frontend   | http://localhost:30080        |
| Prometheus | http://localhost:30090        |
| Grafana    | http://localhost:30030        |

Grafana login: `admin` / `admin`

**If using minikube**, get the URL like this:
```bash
minikube service frontend -n sre-app --url
minikube service prometheus -n sre-app --url
minikube service grafana -n sre-app --url
```

---

## Step 6 — Incident Simulation (Assignment 4)

Simulate Order Service failure (wrong DB config):
```bash
# Break the order-service intentionally
kubectl set env deployment/order-service POSTGRES_URL=postgres://wrong:wrong@order-db:5432/order_db -n sre-app

# Watch Prometheus fire the alert and Grafana show the spike
# Then fix it:
kubectl set env deployment/order-service POSTGRES_URL=postgres://user:pass@order-db:5432/order_db?sslmode=disable -n sre-app
```

---

## Step 7 — Useful Debugging Commands

```bash
# View logs for a service
kubectl logs deployment/order-service -n sre-app

# Describe a pod (shows events, errors)
kubectl describe pod <pod-name> -n sre-app

# Get a shell inside a running pod
kubectl exec -it deployment/order-service -n sre-app -- sh

# Watch auto-scaling in action
kubectl get hpa -n sre-app -w

# Scale manually
kubectl scale deployment order-service --replicas=4 -n sre-app
```

---

## Architecture Recap

```
User → Frontend (NodePort :30080)
         ↓
    order-service:8080 ──gRPC──→ payment-service:50051
         ↓                              ↓
    order-db (postgres)         payment-db (postgres)
         ↓                         RabbitMQ → notification-service
    auth-service:8081
    user-service:8082
    product-service:8083 ← redis (cache)

Monitoring:
  Prometheus (:30090) scrapes all services
  Grafana (:30030) visualizes metrics
  Loki + node-exporter + postgres-exporter + redis-exporter
```

---

## Files Reference

| File | Purpose |
|------|---------|
| `00-namespace.yaml` | Creates `sre-app` namespace |
| `01-secrets.yaml` | DB passwords, JWT secret, RabbitMQ URL |
| `02-infra.yaml` | Redis, RabbitMQ, 5× PostgreSQL |
| `03-microservices.yaml` | All 6 services + frontend |
| `04-monitoring.yaml` | Prometheus, Grafana, Loki, exporters |
| `05-hpa.yaml` | Auto-scaling for order, payment, product |
