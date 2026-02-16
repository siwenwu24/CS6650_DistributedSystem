# HW1b – AWS EC2 Deployment

- EC2 Region: us-west-2 (Oregon)
- Instance type: t2.micro
- OS: Amazon Linux 2023
- Public URL:  
  http://52.26.104.224:8080/albums

## Observations
- EC2 provides a simple and flexible way to deploy backend services using a virtual machine.
- Binding the server to `0.0.0.0` is required to allow external access via the instance’s public IP.
- Security groups function as a firewall and must explicitly allow inbound traffic on the service port.
- Cross-compiling the Go binary locally simplifies deployment by avoiding build dependencies on the EC2 instance.


## Test Result
The performance results show a stable average response time with a clear long-tail distribution.
While most requests complete quickly, occasional latency spikes are observed due to cloud infrastructure variability and limited instance resources.
This highlights the importance of considering tail latency rather than relying solely on average performance metrics.
