### Rate limiter

Quesitons:
If the rate limiter is to be a server side/client side? 
Whether we should inform users/clients who are rate limited? 
What is the expected scale of the system. How much throughput are we looking forward to handle?  
Whether rate limiting is client specific or system specific, like if we would use IP, userId etc to enforce the rate limiting logic

Functional requirements:
1. Limit number to calls to a given time frame (e.g 2 req/sec or 10 accounts/day)
2. How to communicate with client (meaningful response (status + headers))
   1. x-rate-limit-hour-remaining: 1
   2. x-rate-limit-day-remaining: 3
3. Should be able to handle large number of requests
4. For now, let us assume rate limiter is a separate service
5. should have clearly defined APIs such as allowRequest() that would return a boolean signifying if request is to be processed or dropped

Non-functional requirements
1. Highly available service (since our system is a standalone application that will be used by various other services, it should be highly available)
2. Low latency: The rate limiting should not impact the application's response time. Our logic should be efficient and optimized (performance)
3. Fault tolerant: if rate limiter is down, it should not cause failures on the client applications. Failures needs to be handled
4. Resource optimisation: Rate limiter should not be too expensive to implement (Cost efficient)
5. Client side or server side
   1. easy to change it (cl)
   2. possible at application level (ss)
   3. between cl and ss

Storing at Relational DB (not good)
  - might expect 1req/s (throughput 1000 req/sec)
In memory 
  - might expect 1req/ns (throughput 10M req/sec)  

Algorithms:
- Token Bucket (quite common and very easy to implement)
  - Always process req at constant rate
    - Parameters
      - bucket size
      - refill rate (periodicall fill with token)
  - usually used different buckets for different endpoints (accounts,articles,comments)
    - Pros
      - memory efficient
      - allow burts of traffic for short period
    - Cons
      - parameters difficult to get right
- Leaking Bucket
  - A client has to send 18 MB of data at a rate of 6 Mbps (megabits per second) to a server. Let’s assume that the server processes data at a rate of 4 Mbps. If the leaky bucket algorithm is used at the server end, how much capacity must the queue hold so as not to discard any data?
  - size of data to be sent = 18 MB x 8 = 144Mb
  - time taken to transmit = 144Mb / 6Mbps = 24s
  - actial data that server can process in 24s = 4Mbps * 24s = 96Mb => 12MB
  - bucket (queue) size: 18MB - 12MB = 6MB
  - Constant rate
  - FIFO (queue) if queue is already full, req will be dropped
  - Parameters
    - bucket size
    - process rate (1 req/sec)
      - Pros: 
        - memory efficient
        - stable processing rate
      - Cons:
        - weak support for burst traffic
        - parameter difficult to get right
- Fixed window
  - divid time line into fixed size windows
  - same capacity for each window
  - req come counter increment by 1
  - furhter req dropped until new window starts
  - drawback
    - 0,5 - 1 - 1.5 (at the edge req could be doubled)
  - Pros
    - easy to implement
    - memory efficient
  - Cons
    - not accurate
- Sliding Window
  - formula NumOfReqInCurrentWindow + NumOfReqInPrevWindow  * 0,5(overlap percentage)
  - Pros
    - good enought accuracy
    - memory efficient
    - no starvation problem
  - Cons
    - not exact accurancy
- Sliding window log
  - using log or register, capacity  = # entries / timeframe (2req/s)
  - removes outdated timestamps, add timestamp of req in the log
  - Pros:
    - accurate (req will not exceed the rate limit)
    - no starvation problem
  - Cons:
    - not memory efficient
- Sliding window counter (fixed window + sliding window logged)
  - formula: Rate = Rp X ((time frame - overlap time) / time frame) + Rc
    - Rp = number of requests in the previous window
    - Rc = number of requests in the current window

Validation (that our design works)
Scenario 1: Request comes => client Id is say 100 => Rate Limiter pulls rules for id 100 from Rules Cache => Rate Limiter validates if enough tokens are there for request to pass => tokens are there => request allowed and sent to Application server

Scenario 2: Request comes => client Id is say 100 => Rate Limiter pulls rules for id 100 from Rules Cache => Rate Limiter validates if enough tokens are there for request to pass => not enough tokens => request rejected and HTTP code 429 (too many requests) returned to client.

Questions
- How will you make it distributed?
  As a separate scalabe service
- what challenges you forsee if distributed Rate limiter is implemented.
  might be issue with policies, or might be happen if client goest to another service
- Can you identify points of failures in this design.
  rate limeter itsel
- Handling failure when Rate Limiter service goes down
  Implemented leader - node algoithm
- Rate Limting done at other level of the OSI model


Keywords
DDOS attack
Stability
Cost control


- server rate limiter
  - decide on an 'identity' (IP address, UserId, API key)
  - determine ur app's traffic volume breaking point (SLA) (load testing)
  - build rate limiting library, build own
  - centrilized db (increase latency due to enourmouse requests, potentical race condition)
  - distributed db (independent cluster of nodes,client could exceed rate limit momentarily)
    - to enforce the limit, we must set up sticky sesssion in lb to send each consumer to exactly one node.
    - lack of fault tolerance and poses scaling problems when nodes get overloaded

- client side
  - user retry policy with
    - exponential backoff
    - jitter (randomness between sleep duration)
    - retry limit (3-5)
  - be fault tolerant


1. Requirements and goals
  - scope the problem
  - Functional req
  - Non-function req
1. High Level design
  - discuss components
  - how components fit together
1. Detailed design
  - Data modeling
  - Exception handling
  - parallel computing
  - distributed environment
1. Algorithms


1. Request to LB
2. Rate-limiter (client identifier builder + decision maker + request process)
   1. get policy from cache
      1. Policy updates by Policy Service with Policy DB
   2. writes/reads Througout DB to see if particular user blocked or not
   3. Do wee need reject or process later
      1. process later -> put in the queue