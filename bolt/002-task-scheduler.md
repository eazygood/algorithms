### Task Scheduler

A task is a piece of computation work that requires resources (CPU, Memory, storage, network brandwidth) for some specific time.
For example, upload photo or video in multiple resolution or validate photo.
Post comment on Facebook, we dont hold the comment poster until that comment is delivered to all the followers.
That delivery is deligated to an asynchronos task scheduler to do offline.

When to use task scheduler?
- Single OS based node: efficient allocate resources, isnt sufficient if there are billions of tasks
- Cloud computing services: where there are many distributed resources and various tasks from multiple tenants.
- Large distributed systems: in system, many tasks runs in the background against a single request by a user. Handles billions of tasks and schedules them in parallel.
  
Functional requirements:
1. Submit tasks: the system allow users to submit tasks for execution
2. Remove task: the system should allow user to cancel submitted task
3. Allocate resources: the system should be able to allocate the require resources to each task
4. Release resources: after successfully executing a task, should take back  the resources assigned to the task.
5. Efficient resource utilization: the resources (CPU and memory) must be used efficiently in terms of time, cost. Efficienct means that we do not waste resources. Light task can be executed on a cheap resource.
6. Monitor task execution: the task execution should be monitored and resheduled if the task fails to execute
7. Show task status to user.

Non-functional requirements:
1. Availability: should be highly available to schedule and execute task.
2. Durability: system should be durable and should not be lost.
3. Scalability and fault-tolerance.
4. Avoid duplicate tasks
5. Bounded waiting time: user should not keep on waiting infinity time. If the waiting time the users crosses a certain threshold, the should be notified.


Required components
- API (create/update/get/getList)
- LB
- submitter + uuid generator
  - partition key + jobID (shard_id + 1)
- Database (SQL, NoSQL, Graph)
  - Relation DB (job_id, user_id, execution_cap, current_retries, total_attemps, interval(week, month), status
    (new, claimed, processig, success, failed), endpoint/script)
- Job Scheduler (batch processing, prioritizing)
- Queues (urgent job, job might be delayed, periodic job)
- Job Executor
  - orchestrator (consume messages, find worker, assign the job, commit the index)
  - workers (worker-1..n) (regulary updates local db with timestamp)
  - health checker (scans local table ~10sec, if no row has not been updated in 30 sec, retry it by pushing the job ID in the queue) using consistent hash if no heartbeat for workers received
  - local DB
- Dead letter queue for misbehaving jobs
- 
