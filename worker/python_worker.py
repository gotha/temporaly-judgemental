import asyncio
from temporalio.client import Client
from temporalio.worker import Worker
#from event_processor import ../activities/processor

from temporalio import activity

@activity.defn(name="event-processor")
async def event_processor() -> str:
    print("hello_from_python caled")
    return f"Hello from Python!"

async def main():
    client = await Client.connect("localhost:7233")
    worker = Worker(
        client,
        task_queue="daily-processing-queue",
        activities=[event_processor],
    )

    await worker.run()


if __name__ == "__main__":
    asyncio.run(main())
