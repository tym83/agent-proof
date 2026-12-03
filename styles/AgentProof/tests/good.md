# How we cut Kubernetes upgrade time on bare metal

Last month a minor Kubernetes upgrade on our three-node lab cluster took 41 minutes, and most of that time went to draining nodes one at a time.

## What we changed

We moved the drain step into the operator, so the controller now cordons a node, waits until its pods are rescheduled, and then upgrades it. The operator checks each step with the API server instead of sleeping for a fixed interval, which is why it no longer waits longer than it has to.

The next upgrade took 12 minutes. That number covers the whole cluster, from the first cordon to the last node reporting ready, and we measured it three times with the same versions.

## What still needs work

Storage nodes are slower, because DRBD has to resynchronize each volume after a restart. We plan to start the next node while the previous one finishes its resync, and we will publish the numbers when that lands in a release.

To try it, run the installer with the upgrade flag:

```bash
cozystack upgrade --drain-in-operator
```

If the command fails, it prints the node and the pod that blocked the drain, so you can decide whether to wait or evict it by hand.
