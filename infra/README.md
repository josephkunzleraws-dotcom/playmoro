# infra

Hosting for playmoro.io. Not started.

`cdk/` will be the AWS app. `docker/` will be shared images. Each game still has the Dockerfile it shipped with, under `apps/`.

The intended shape is a static frontend per game, one shared ECS service behind a load balancer, and Postgres for users and scores. Domain and deploy work comes after this repo.
