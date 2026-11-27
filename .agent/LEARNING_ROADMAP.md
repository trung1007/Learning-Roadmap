# Infrastructure learning roadmap

Baseline v0.3.1. The original eight phase titles and broad subjects were recovered from the earlier roadmap discussion; the exact lesson grouping and identifiers below are a proposed reconstruction, not a verbatim recovery. Accept or amend before authoring all content. Lessons are ordered within and across phases; each lesson has a final assessment. No assessment may require later material. Integrated final lessons synthesize the phase without a separate phase exam. The original learning session's precise progress is not established; the app starts fresh.

## Phase 1 — Linux Fundamentals (9 lessons)
| ID | Lesson | Required outcomes / lab |
|---|---|---|
| L01-01 | Operating systems, kernel and user space | Explain kernel/user space, system calls, hardware/resource mediation; identify OS/kernel in Linux VM or Ubuntu. Lab required. |
| L01-02 | Processes and signals | Explain PID/PPID, process lifecycle, fork/exec concepts, signals, foreground/background; inspect and safely terminate own process. Required. |
| L01-03 | Filesystem and paths | Explain hierarchy, absolute/relative paths, inode/link concepts, file descriptors; create files/links in temp dir. Required. |
| L01-04 | Users and permissions | Explain UID/GID, rwx, ownership, directory permissions, sudo; demonstrate access denial on own temp files. Required. |
| L01-05 | Memory and CPU | Explain virtual memory, RSS, page cache, swap, CPU/load distinction; inspect top/free/ps, no stress against host. Required. |
| L01-06 | Services and logs | Explain daemon, systemd units and journald; inspect logs and create disposable user service in Linux. Required. |
| L01-07 | Bash and shell tooling | Pipes, redirection, exit codes, env, quoting, grep/find; write bounded diagnostic script. Required. |
| L01-08 | SSH and storage | Explain SSH keys/host verification, mounts, disk capacity vs inodes; practise disposable SSH endpoint or inspect own keys metadata, df/du. Required. |
| L01-09 | Linux troubleshooting | Diagnose own process, permission, storage or service issue using evidence; distinguish user/kernel responsibility. Required. |

## Phase 2 — Networking Fundamentals (10 lessons)
| ID | Lesson | Required outcomes / lab |
|---|---|---|
| L02-01 | Network layers and TCP/IP | Explain encapsulation, Ethernet/MAC, ARP, IP and transport; inspect interfaces and local neighbors. Required. |
| L02-02 | IP addressing and CIDR | Calculate subnet, prefix, local vs remote network; inspect addresses and routes. Required. |
| L02-03 | TCP, UDP and sockets | Explain handshake, reliability, ports, bind/listen/connect, address conflicts; run disposable local listeners. Required. |
| L02-04 | Routing and default gateways | Explain route lookup and gateway; inspect routes and trace safe lab path. Required. |
| L02-05 | DNS and DHCP | Explain name resolution, caching, records, DHCP lease; use dig and inspect lab config. Required. |
| L02-06 | NAT and port forwarding | Explain SNAT/DNAT, connection tracking and address translation; observe disposable network setup. Required. |
| L02-07 | HTTP and HTTPS/TLS | Explain methods/status, headers, TLS identity/trust; inspect local server and test TLS. Required. |
| L02-08 | Firewalls and network diagnosis | Explain packet filtering, allow/deny, timeout vs refusal; diagnose disposable VM rules without touching production. Required. |
| L02-09 | Proxies and load balancing | Explain forward/reverse proxy, L4/L7, health and balancing; run local reverse proxy and two toy services. Required. |
| L02-10 | End-to-end network troubleshooting | Trace DNS, routes, TCP, TLS and HTTP for broken local toy service; defend root cause. Required. |

## Phase 3 — Docker and Containers (9 lessons)
| ID | Lesson | Required outcomes / lab |
|---|---|---|
| L03-01 | Containers vs virtual machines | Explain shared Linux kernel, namespaces and cgroups; inspect PID/network namespace in Linux VM. Required. |
| L03-02 | Images, layers and registries | Explain image vs container, tags/digests, layers and pull; inspect image and history. Required. |
| L03-03 | Dockerfile and build cache | Build Go toy app, explain COPY/RUN/cache, multi-stage build and context. Required. |
| L03-04 | ENTRYPOINT, CMD and lifecycle | Explain exec form, args, PID 1, stop/signals; run and inspect toy container. Required. |
| L03-05 | Container networking and ports | Explain bridge, network namespaces, localhost, port publishing and host conflicts; test two containers using same internal port. Required. |
| L03-06 | Volumes and bind mounts | Explain persistence and ownership; test volume surviving container recreation. Required. |
| L03-07 | Docker Compose | Define app/service dependency, DNS and readiness; run local multi-container stack. Required. |
| L03-08 | Architectures and container security | Explain amd64/arm64, multiarch, least privilege, secrets, image scanning concepts; inspect and run non-root image. Required. |
| L03-09 | Container troubleshooting | Diagnose build, entrypoint, network, resource and volume failures in disposable stack. Required. |

## Phase 4 — Kubernetes Core (11 lessons)
| ID | Lesson | Required outcomes / lab |
|---|---|---|
| L04-01 | Architecture and control loop | Explain control plane, API server, etcd, scheduler, controllers, kubelet and desired state; create local cluster and inspect. Required. |
| L04-02 | Pods and container lifecycle | Explain Pod scheduling, shared network, restart behavior; run multicontainer Pod. Required. |
| L04-03 | Deployments and ReplicaSets | Explain reconciliation, replicas, rollout and rollback; deploy toy app and observe update. Required. |
| L04-04 | Services and discovery basics | Explain labels/selectors, ClusterIP and stable service abstraction; connect toy Pods via Service. Required. |
| L04-05 | ConfigMaps and Secrets | Explain configuration injection, updates, Secret encoding vs encryption; use fake secret only. Required. |
| L04-06 | Namespaces and workload organization | Explain scope, context and namespace isolation limits; use dedicated lab namespace. Required. |
| L04-07 | StatefulSets and persistent storage | Explain stable identity, PV/PVC/storage class and reclaim concepts; use disposable local storage. Required. |
| L04-08 | Probes and lifecycle hooks | Explain startup/readiness/liveness; simulate readiness failure. Required. |
| L04-09 | Resource requests and limits | Explain scheduling, CPU throttling, OOM, QoS basics; inspect bounded toy workload. Required. |
| L04-10 | Autoscaling and scheduling | Explain HPA inputs and prerequisites, node constraints, affinity/taints basics; use local metrics if supported. Required. |
| L04-11 | Kubernetes core troubleshooting | Diagnose Pending, CrashLoopBackOff, ImagePullBackOff, misconfigured selectors/probes; inspect events and logs. Required. |

## Phase 5 — Kubernetes Networking (7 lessons)
| ID | Lesson | Required outcomes / lab |
|---|---|---|
| L05-01 | Pod network model and CNI | Explain Pod IP, node network, CNI responsibilities and cross-node communication; inspect local cluster. Required. |
| L05-02 | Service dataplane | Explain ClusterIP, EndpointSlice, kube-proxy or alternative dataplane; inspect selectors/endpoints. Required. |
| L05-03 | Kubernetes DNS | Explain CoreDNS, service FQDN, namespace search and DNS policies; run diagnostic Pod. Required. |
| L05-04 | Service exposure | Compare ClusterIP, NodePort, LoadBalancer and port-forward; use local exposure only. Required. |
| L05-05 | Ingress and Gateway concepts | Explain L7 routing, controller requirements and TLS termination; configure local supported controller. Required. |
| L05-06 | NetworkPolicy | Explain ingress/egress selectors and CNI enforcement dependency; default deny + allow in disposable namespace. Required. |
| L05-07 | Cluster networking troubleshooting | Trace application -> DNS -> Service -> endpoints -> Pod; diagnose DNS, selector and policy failures. Required. |

## Phase 6 — CI/CD and GitOps (7 lessons)
| ID | Lesson | Required outcomes / lab |
|---|---|---|
| L06-01 | Git and delivery lifecycle | Explain commits, branches, reproducible builds and release flow; use local toy repo. Required. |
| L06-02 | CI pipelines | Explain build/test/lint stages, failure gates and artifacts; create and run local equivalent pipeline. Required. |
| L06-03 | Registry and release artifacts | Explain immutable versions, provenance basics and promotion; build tagged image and inspect digest. Required. |
| L06-04 | Kubernetes configuration management | Explain manifests, Kustomize overlays and Helm templating; render and validate local manifests. Required. |
| L06-05 | Continuous delivery and rollouts | Explain rolling, blue/green and canary tradeoffs, rollback criteria; implement safe local rolling release. Required. |
| L06-06 | GitOps reconciliation | Explain desired state in Git, drift, sync and Argo CD/Flux concepts; use local GitOps lab or documented simulation. Required. |
| L06-07 | Delivery troubleshooting | Diagnose failing tests, wrong image tags, bad manifests and drift; demonstrate recovery. Required. |

## Phase 7 — Observability and Troubleshooting (7 lessons)
| ID | Lesson | Required outcomes / lab |
|---|---|---|
| L07-01 | Observability fundamentals | Distinguish metrics/logs/traces/events, symptoms vs causes, cardinality; instrument toy service. Required. |
| L07-02 | Metrics and Prometheus | Explain counters/gauges/histograms, scraping and PromQL basics; run local collector. Required. |
| L07-03 | Dashboards and alerting | Explain latency/error/saturation indicators, alert symptoms and noise; build local Grafana dashboard. Required. |
| L07-04 | Logging | Explain structured logs, correlation IDs, aggregation and sensitive-data filtering; analyse toy service logs. Required. |
| L07-05 | Distributed tracing | Explain spans, trace context, sampling and OpenTelemetry; trace local two-service request. Required. |
| L07-06 | SLI, SLO and error budgets | Define measurable reliability targets and error budget; compute from sample local metrics. Optional lab. |
| L07-07 | Incident troubleshooting | Reproduce bounded local incident, form hypotheses, correlate telemetry, mitigate, write blameless postmortem. Required. |

## Phase 8 — Production Engineering (8 lessons)
| ID | Lesson | Required outcomes / lab |
|---|---|---|
| L08-01 | Production architecture and failure domains | Explain redundancy, dependency failure, blast radius and single points of failure; design toy system. Optional lab. |
| L08-02 | High availability and resilience | Explain health checks, timeouts, retries/backoff, circuit breaking and graceful degradation; simulate local failures. Required. |
| L08-03 | Distributed systems fundamentals | Explain consistency, replication, partition tradeoffs, idempotency and messaging semantics; test duplicate requests. Required. |
| L08-04 | Security and least privilege | Explain RBAC, workload identity, secret handling, supply-chain risks and network boundaries; inspect local RBAC. Required. |
| L08-05 | Backup and disaster recovery | Explain RPO/RTO, backup validation and restore; restore a disposable backup dataset or isolated hosted test database (never the learner database); no local database installation required. Required. |
| L08-06 | Infrastructure as code | Explain declarative state, plan/apply, drift and Terraform concepts; use offline/local provider only. Required. |
| L08-07 | Capacity and operational readiness | Explain resource sizing, load testing, graceful shutdown, runbooks and deployment checks; bounded local test. Required. |
| L08-08 | Capstone production engineering | Containerize a toy app or learning app, deploy to disposable Kubernetes, observe, inject safe failure, recover and document tradeoffs. Required. |

Total: 68 proposed lessons. All require a final assessment, including capstone. Phase 1 contains 9 lessons. Never use a shared workplace cluster; all cluster labs use an explicitly identified disposable local context. Check current official documentation for version-dependent commands and tooling before publishing; record tested versions or label untested instructions. No real cloud costs or external accounts required.

## Content contract
`curriculum/manifest.json`: `{version,phases:[{id,title,order,lessons:[{id,title,order,description,objectives:[{id,text,critical}],prerequisite_ids,published,body_file,labs:[{id,title,required,file}],assessment_file}]}]}`. Paths relative to root; stable phase/lesson/objective/lab IDs; ordered arrays; exact counts above. Explicit predecessor ID for every lesson except first. Unpublished lessons may omit files; published require all declared files. Every objective measurable, at least one critical objective per lesson. Validate manifest uniqueness, order, prerequisites, path confinement, files, private bank coverage and references on startup and in tests.

`lesson.md`: heading/title, prerequisites, objectives, mental model, theory (simple English), worked example, common misconceptions, practice questions (not final questions), lab references, summary, authoritative references with URLs and versions where appropriate. Use Go/backend/NATS analogies only if taught concepts support them; do not require NATS installation. Keep code examples runnable or clearly mark illustrative. Distinguish Linux host vs macOS/Linux guest. No final answer key in public content.

`lab-*.md`: objective, required/optional, estimated effort (optional), environment prerequisites, safety and context checks, steps, expected observations (not fabricated actual output), verification, troubleshooting prompts, evidence submission, cleanup. Include Ubuntu/macOS differences; Linux-specific commands run in VM/guest on macOS. Destructive actions scoped to disposable resources with warning and cleanup. No privileged host mutation by default.

`assessment.private.json`: `{variants:[{id,questions:[{id,type,prompt,objective_ids,max_points,options?,correct_option_id?,criteria?:[{id,objective_id,max_points,anchors:[{points,description}],critical_min_points?}],critical?:boolean,explanation}]}]}`. type `mcq|free_text|scenario`. MCQ uses options and correct_option_id, critical flag means full-score gate. Other types use criteria, integer anchors including 0/max, explicit critical thresholds where applicable, no MCQ fields. Bank must satisfy BR-04; critical coverage must match manifest critical objectives. Keep server-only. Validate every variant equals 100 max points, minimum five questions/three reasoning items, matching objective coverage. Assess technical reasoning, not spelling or unsupported command memorization.

## Authoring and validation
Phase 1 full content first; each next phase published only after content review and tests. Agent must create actual lesson/lab/private bank files following these contracts, not merely render this outline. Verify each lesson's references, examples, prerequisites and rubric; run safe lab commands in a disposable environment when available, disclose any unverified commands. Review content for future-topic leakage; an example may preview a later idea but assessment must not require it. Do not imply the roadmap outline itself constitutes completed course material.
