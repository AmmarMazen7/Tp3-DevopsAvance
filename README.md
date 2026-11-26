# perf-lab-tp : RED metrics on a microservice chain with eBPF (Grafana Beyla)

* services/order-api       Python FastAPI (service A) - no telemetry library
* services/pricing-engine  Go (service B)             - no telemetry library, fault injection by env vars
* k8s/                     namespace, deployments, Beyla DaemonSet, ServiceMonitor
* infra/                   kind cluster config, kube-prometheus-stack values
* load/order.js            k6 scenario (constant 50 RPS / ramp to 150 RPS)
* grafana/                 dashboard JSON export
* results/                 k6 summaries
