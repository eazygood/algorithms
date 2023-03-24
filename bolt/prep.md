Check if All Characters Have Equal Number of Occurrences https://leetcode.com/problems/check-if-all-characters-have-equal-number-of-occurrences/description/
121. Best Time to Buy and Sell Stock https://leetcode.com/problems/best-time-to-buy-and-sell-stock/
438. Find All Anagrams in a String https://leetcode.com/problems/find-all-anagrams-in-a-string/
523. Continuous Subarray Sum https://leetcode.com/problems/continuous-subarray-sum/
209. Minimum Size Subarray Sum https://leetcode.com/problems/minimum-size-subarray-sum/
64. Minimum Path Sum https://leetcode.com/problems/minimum-path-sum/
151. Reverse Words in a String https://leetcode.com/problems/reverse-words-in-a-string/description/
560. Subarray Sum Equals K https://leetcode.com/problems/subarray-sum-equals-k/

System designs 
https://leetcode.com/discuss/interview-experience/3279975/BOLT-Interview-REJECT/1830160

Make Number of Distinct Characters Equal https://leetcode.com/problems/make-number-of-distinct-characters-equal/description/
The Number of the Smallest Unoccupied Chair https://leetcode.com/problems/the-number-of-the-smallest-unoccupied-chair/description/


Best buy and sell stocks https://leetcode.com/problems/best-time-to-buy-and-sell-stock-iii/solutions/1326824/complete-explanation-of-the-buy-and-sell-stock-problems-using-dp/

System design
system design - focus on your strong points e.g. pick one of scalability, availability, reliability etc and insist on it during the deep dive

-  design a rate limiter for two REST endpoints which was authenticated by an API key and ran on a single server. Had to come up with API key format and discuss different versions how to code the rate limiter and how I would change my approach for multiple server instances. Total time was about 1.5h. After the 3rd interview I drew out of the process as it had already taken too much time and there were a few more interviews in the pipeline.
-  request limiter solution with different scenarions (hashmap, database etc). There was also a diagram for the last interview to explain the design.
-  create a small scheduler service for company to run some executables that are sent to service by teams. Given 4 methods like create, delete, run, getHistory for jobs. Several machines, enough memory and resources, don't use ready solutions. (Design a scheduler system).
-  Same-old cron job scheduler (The interview is unstructured, you can insist on whatever your strong points are - e.g. I spent 10 min on fault tolerance and I got strong yes on that, not touching autoscaling/capacity estimation too much.)
-  service for managing car orders
-  API for rides

TIPS:
- I would say focus more on core logic rather than capacity estimations, unless they ask for it.
-  The requirements would be abstract and you would be tested on your choices, eg: why this technology?, how scalable is this? etc.
-  I believe you missed couple of basic things 
1. Retry architecture how will you handle auto restart
2. Sudden Surge in jobs if users add jobs at same time any way to control it 
3. Dependency of jobs 
4. suppose you add a new job in a list of dependent jobs how will you handle 
5. Some stats to measure the performance of jobs (If a jobs slows down significantly some day you dont have metrics to capture that). 
6. Also for job architecture may be the interviewer did not like No-sql database thats over kill 
7. When you schedule jobs in cron you dont need Kafka to handle logs its again over kill...
But its easy for me to give feedback afterward as I was not facing the interview but I must say you did manage to show a very good representation of your concepts.

- Start with simple solution.

https://www.tryexponent.com/blog/rate-limiter-system-design
Rate limiter
- do we need to wrtie a scalable and able handle load solution?
- what about max connections in the Load Balance and max threads count on the service endpoint? Do we still need throttling?

- availability and failure tolerance, are important? if do not throttle or not we dont throttle

## Functional questions
How to identify request?
- by IP or userID
Are we okey with increased latency?
- No, it should not affect the API's response time
- minimal affect on HTTP response time

Client or Server Rate Limiter?
- server
What is the use case, do we need some sort of service, which anyone can use or for some specific usecase?


What should I tell the API user?
- meaningufl (429)

Alogithms.
- Leaky bucket
- Token bucket 
- fix window (for 1 hour example) - certain number of request 
- sliding window counter - 1 hour since last request and window are moving
- sliding log window (using timestamp)

What data do u need to implement rate limiter
- ip or user id
- number of request in the last X minutes (sliding window)
- timestamp of latest request per userID/IP

Where should we store the data?
- MySQL (no good option)
- NoSQL (store data in memory, quick access, minimal computational)
  
Important latencies	
L1 cache reference 0.9 
L2 cache reference 2.8 
L3 cache reference 12.9 
Main memory reference 100 
Compress 1KB with Snzip 3,000 (3 microseconds)
Read 1 MB sequentially from memory 9,000 (9 microseconds)
Read 1 MB sequentially from SSD 200,000 (200 microseconds)
Round trip within same datacenter 500,000 (500 microseconds)
Read 1 MB sequentially from SSD with speed ~1GB/sec SSD 1,000,000 (1 milliseconds)
Disk seek 4,000,000 (4 milliseconds)
Read 1 MB sequentially from disk 2,000,000 (2 milliseconds)
Send packet SF->NYC 71,000,000 (71 milliseconds)

QRP Important rates
QPS handled by MySQL 1000
QPS handled by key-value store 10,000
QPS handled by cache server 100,000–1 M

RPScpu = NUMcpu * 1/TASKtime
RPSmemory = RAMsize/WORKERmemory * 1/TASKtime