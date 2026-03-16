# Prometheus and Alertmanager Testing

## Deploy Environment

```none
ansible-playbook ./deploy-playbook.yml -e gmail_username='user.name' -e gmail_auth_token='token'
```

## Start Containers

```none
docker-compose up -d
```

## Check Localhost Sites

- <http://localhost:9090/new/graph?g0.expr=my_test_metric&g0.tab=1&g0.stacked=0&g0.range_input=1h>
- <http://localhost:9090/alerts>
- <http://localhost:9093/#/alerts>
- <http://localhost:9001/metrics/>
- <http://localhost:9002/metrics/>
- <http://localhost:9003/metrics/>
- <http://localhost:9004/metrics/>

## Perform Testing

I created this to adjust the metric values in the httpd containers which are being scraped by prometheus. You can adjust the numbers in the /opt/httpd locations and prometheus will scrape. No restarts needed.

## Cleanup Environment

Cleanup deployed files

```none
ansible-playbook ./deploy-playbook.yml -e cleanup=true
```

Cleanup Docker

```none
docker-compose down; docker volume prune -f; docker system prune -af
```

## Build the webhook with the Dockerfile and deploy

The webhook can be used to get the output of the json so you can better understand what Prometheus is sending.

Webhook will build with ansible-playbook command above, but can manually build with the following:

```none
docker build -t webhook .
```

Then manually change the commented out code in the alertmanager.yml.j2 to use webhook_configs.

Re-deploy with the changes

```none
ansible-playbook ./deploy-playbook.yml -e gmail_username=${USERNAME} -e gmail_auth_token=${GMAIL_TOKEN}
```

Stop and start environment

```none
docker-compose down; docker volume prune -f; docker-compose up -d
```

## References

- [https://prometheus.io/docs/alerting/configuration/#email_config](https://prometheus.io/docs/alerting/configuration/#email_config)
- [https://prometheus.io/docs/alerting/notification_examples/](https://prometheus.io/docs/alerting/notification_examples/)
- [https://prometheus.io/docs/alerting/notification_examples/#defining-reusable-templates](https://prometheus.io/docs/alerting/notification_examples/#defining-reusable-templates)
- [https://prometheus.io/blog/2016/03/03/custom-alertmanager-templates/](https://prometheus.io/blog/2016/03/03/custom-alertmanager-templates/)
- alertmanager config example: [https://github.com/prometheus/alertmanager/blob/master/doc/examples/simple.yml](https://github.com/prometheus/alertmanager/blob/master/doc/examples/simple.yml)
- [https://golang.org/pkg/text/template/](https://golang.org/pkg/text/template/)
