# What happens when a worker dies

A worker that claims a job holds a **lease** on it, 30 seconds by default, and extends the lease
while the handler runs. If the process crashes, hangs or loses its network, the heartbeats stop, the
lease ends and any other worker puts the job back into the queue.

The worker that went silent may still be alive. Every claim raises the **lease token** of the job,
and a result is only accepted with the current token. So an old worker cannot overwrite what a new
one did.

## What this does not promise

A job can run more than once. A worker may finish the outside action, such as sending a message, and
die before it could record that. Make every handler safe to repeat.
