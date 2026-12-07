# Catalog Service

The service downloads movies from the external movie stand, stores them in PostgreSQL and uses Redis for the search index and response cache. It provides JSON, gRPC and a small server-rendered HTML interface.

At startup the application applies SQL migrations, synchronizes the catalog (including optional movie details for records that already exist) and rebuilds the Redis index. The HTTP and gRPC servers start after initialization is complete.

## Docker Compose

Start the application, PostgreSQL and Redis:

```bash
docker compose up --build
```

The web interface is available at `http://localhost:8080`, the HTTP API on the same address, gRPC at `localhost:9090`, and Swagger at `http://localhost:8080/swagger/`.

`MOVIE_BASE_URL` can be overridden when the stack starts:

```bash
MOVIE_BASE_URL=https://example.com docker compose up --build
```

The published ports can also be changed with `HTTP_PORT` and `GRPC_PORT`:

```bash
HTTP_PORT=8081 GRPC_PORT=9091 docker compose up --build
```

Stop the containers:

```bash
docker compose down
```

Remove the containers together with the PostgreSQL volume:

```bash
docker compose down -v
```

## Configuration

The application reads these environment variables:

- `MOVIE_BASE_URL` — external movie stand URL, defaults to `https://homeworksite.site`;
- `HTTP_ADDR` — HTTP listen address, defaults to `:8080`;
- `DATABASE_URL` — PostgreSQL DSN;
- `REDIS_ADDR` — Redis address in `host:port` format.

Compose uses the service names `postgres` and `redis` in these addresses. Kubernetes reads ordinary settings from `catalog-config` and the PostgreSQL DSN and password from `catalog-secret`.

## HTTP API

```bash
curl "http://localhost:8080/load-movies?from=1&to=3"
curl "http://localhost:8080/last-movie"
curl "http://localhost:8080/search?q=solaris"
curl "http://localhost:8080/health"
```

Search uses words from movie titles and directors. Several words are combined with OR. Redis stores the index as `word -> movie IDs` and caches complete search results for one hour.

## Web interface

Open `http://localhost:8080/` after the service finishes synchronization. Enter a movie title or a director in the form. The form sends a `GET` request to `/results?q=...`; the results page calls the same application search logic as the JSON `/search` endpoint.

Movies can contain the optional fields `genre`, `duration_minutes`, `wikidata_id`, `poster_image_url` and `ratings`. The PostgreSQL migration keeps existing rows and allows `NULL` in all five columns. Missing details do not prevent a movie from appearing in search results.

For the pull request, record a short clip that shows the form, a successful search and an empty result, then attach the video directly to the PR description (or add its uploaded link here).

## Kubernetes

The manifests in `k8s/` run PostgreSQL, Redis and two replicas of `catalog-service` in the current namespace.

Build the image:

```bash
docker build -t catalog-service:local .
```

For Minikube, load the local image and apply the manifests:

```bash
minikube start
minikube image load catalog-service:local
kubectl apply -f k8s/
kubectl rollout status deployment/postgres
kubectl rollout status deployment/redis
kubectl rollout status deployment/catalog-service
```

For kind, load the image with this command instead:

```bash
kind load docker-image catalog-service:local
```

Check that both application replicas are ready:

```bash
kubectl get pods -l app=catalog-service
```

Example output:

```text
NAME                               READY   STATUS    RESTARTS   AGE
catalog-service-6d8d9f6b6c-abcde   1/1     Running   0          2m
catalog-service-6d8d9f6b6c-fghij   1/1     Running   0          2m
```

Forward the HTTP port and make a request:

```bash
kubectl port-forward service/catalog-service 8080:8080
curl "http://localhost:8080/search?q=solaris"
```

Example response:

```json
[{"id":1,"title":"Solaris","year":1972,"director":"Andrei Tarkovsky","genre":"Drama","duration_minutes":167,"wikidata_id":"Q29658","poster_image_url":"https://example.com/poster.jpg","ratings":8.1}]
```

Change the number of application replicas:

```bash
kubectl scale deployment/catalog-service --replicas=3
kubectl get deployment catalog-service
```

To change the movie stand URL, edit `MOVIE_BASE_URL` in `k8s/01-config.yaml`, apply the file and restart the application pods:

```bash
kubectl apply -f k8s/01-config.yaml
kubectl rollout restart deployment/catalog-service
```

Remove the Kubernetes resources and stop Minikube:

```bash
kubectl delete -f k8s/
minikube stop
```

## Checks

```bash
go test ./...
go test -coverpkg=./... -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
go vet ./...
go build ./...
```

The second command is the coverage check used by CI. The total statement coverage must remain strictly above 70%.
