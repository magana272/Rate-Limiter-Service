          Feature: Rate Limiting
                As an API provider
                I want to limit the number of requests from each client
                So that my backend services are protected from overload

            Scenario: Request within rate limit
                Given the rate limit is 100 requests per minute
                And the client "client-123" has made 50 requests this minute
                When the client sends a new request
                Then the request should be forwarded to the backend
                And the response header "X-RateLimit-Remaining" should be "49"

            Scenario: Request exceeds rate limit
                Given the rate limit is 100 requests per minute
                And the client "client-123" has made 100 requests this minute
                When the client sends a new request
                Then the response status should be 429
                And the response header "Retry-After" should indicate wait time
                And the response body should contain "Rate limit exceeded"

            Scenario: Rate limit window reset
                Given the rate limit is 100 requests per minute
                And the client "client-123" has exhausted their limit
                When 60 seconds have passed
                And the client sends a new request
                Then the request should be forwarded to the backend
                And the response header "X-RateLimit-Remaining" should be "99"

            Scenario: Whitelisted client bypass
                Given the client "admin-client" is whitelisted
                When the client sends 1000 requests in 1 minute
                Then all requests should be forwarded to the backend

            Scenario: Blacklisted client blocked
                Given the client "malicious-client" is blacklisted
                When the client sends a request
                Then the response status should be 403
