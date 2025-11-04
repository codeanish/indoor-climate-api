# indoor-climate-api
Collects data from Sensors around my house and stores the climate data into influxdb

## Running locally
docker-compose.yaml has been included to be able to bring up the stack locally using docker-compose. There is a sample.env file included, rename this to .env and edit the file to include all the variable values you want.

## Deploying to K8s
This API has been packaged and sent to Dockerhub and can be pulled from `codeanish/climate-sensor-data-logger:latest`. There is a kubernetes manifest file called climate-api.yaml which deploys the API to kubernetes. It assumes a namespace called climate-sensor exists. It also assumes a configmap called `indoor-climate-api-config` exists as well as a secret called `indoor-climate-api-secret`. These entries can be created by running the following kubectl commands:

```
kubectl create ns climate-sensor
kubectl create configmap indoor-climate-api-config --from-env-file=.config.env -n climate-sensor
kubectl create secret generic indoor-climate-api-secret --from-env-file=.secrets.env -n climate-sensor
```

Files called sample.config.env and sample.secrets.env exist in the repo. Rename these files to `.config.env` and `.secrets.env` and amend the parameters to align with your needs.

You can then deploy the application by running the following command:

```
kubectl apply -f climate-api.yaml
```