# Temporal LLM as a Judge

## Run

```bash
docker-compose up
```

Create Kafka topic `MyTopic`

Create 2 S3 buckets `mybucket1` and `mybucket2`

```sh
# run multiple times to produce messages
go run cmd/event-emitter/main.go

# run once to get all messages and put them in s3
go run cmd/event-consumer/main.go

# evaulate all messages in mybucket1 and put the result in mybucket2
uv run cmd/event-processor/main.py     

# produce report 
go run cmd/reporter/main.go
```

## Run with Temporal

1. Start Temporal server locally:
```bash
temporal server start-dev
```

3. Run the workers:
```bash
go run worker/main.go
uv run worker/python_worker.py
```

4. Create the schedule (in another terminal):
```bash
go run schedule/main.go
```

