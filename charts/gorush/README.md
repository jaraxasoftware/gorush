# gorush

![Version: 0.0.0-SNAPSHOT](https://img.shields.io/badge/Version-0.0.0--SNAPSHOT-informational?style=flat-square) ![AppVersion: 0.0.0-SNAPSHOT](https://img.shields.io/badge/AppVersion-0.0.0--SNAPSHOT-informational?style=flat-square)

Jaraxa implementation of Gorush on Kubernetes

**Homepage:** <https://github.com/jaraxasoftware/gorush/tree/staging/charts/gorush>

## Maintainers

| Name | Email | Url |
| ---- | ------ | --- |
| Sergio Jurado | <sergio.jurado@jaraxa.com> |  |

## Source Code

* <https://github.com/jaraxasoftware/gorush>

## Values

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| brand.default.android.api_key | string | `"AAAA4SKa3Qo:APA91bFTRMA4mOpaNcLRfXEDMBRtqUmfHty9R0zBH7wLVygwbxs3fsIMwIqyULRziLyIteF9m0ITbM4x9Cs7Jez18nVplffs65kbwDjwDYNgSl0hjAos79MBh9grIV7CP29XlkHlU5Eb"` |  |
| brand.default.ios.key_file | string | `"dkv-push.pem"` |  |
| brand.default.ios.max_concurrent_pushes | int | `100` |  |
| brand.default.ios.password | string | `"Dresd3Ka-uBe!"` |  |
| brand.default.vapid.enabled | bool | `true` |  |
| brand.default.vapid.privateKey | string | `"bu8A3XDLXeaYcRbdFfQ2tST57oS3DAkCCCcVPzgBmic"` |  |
| brand.default.vapid.publicKey | string | `"BMw9F4_j9GwdbdtJhjNtG1FMnroo3eQkXhCkQQZ6t84UN45vRaW8GF-KJl8VwUl5xGOxU3FeG59r-rppBtVrhOA"` |  |
| brand.qcplus.android.api_key | string | `"AAAA5SkSuNY:APA91bHz6pSYn4c4VelZ5gcgM3QlVudOpUOdSNDgJvN57wnmlDrihsxoUnowmDYRMDSPoWMweOmfhK9pqoHOMEJDw27ziOqs4VJEj2HIGPynPXlRfKG23soZORkq59bWsh4bsbas5e1G"` |  |
| brand.qcplus.ios.key_file | string | `"dkv-talento-qcplus-preprod-push.p12"` |  |
| brand.qcplus.ios.key_type | string | `"p12"` |  |
| brand.qcplus.ios.max_concurrent_pushes | int | `100` |  |
| brand.qcplus.ios.password | string | `"talentomobile"` |  |
| brand.qcplus.ios.production | bool | `false` |  |
| brand.qcplus.vapid.enabled | bool | `true` |  |
| brand.qcplus.vapid.privateKey | string | `"bu8A3XDLXeaYcRbdFfQ2tST57oS3DAkCCCcVPzgBmic"` |  |
| brand.qcplus.vapid.publicKey | string | `"BMw9F4_j9GwdbdtJhjNtG1FMnroo3eQkXhCkQQZ6t84UN45vRaW8GF-KJl8VwUl5xGOxU3FeG59r-rppBtVrhOA"` |  |
| certs.name | string | `"gorush-certs"` |  |
| certs_dir | string | `"/certificates/"` |  |
| certs_dir_voip | string | `"/certificates_voip/"` |  |
| config_dir | string | `"/config/"` |  |
| deployAnnotations."wave.pusher.com/update-on-config-change" | string | `"true"` |  |
| env | string | `nil` |  |
| image.pullPolicy | string | `"IfNotPresent"` |  |
| image.repository | string | `"draft"` |  |
| image.tag | string | `"dev"` |  |
| ingress.annotations | object | `{}` |  |
| ingress.classAnnotation | string | `""` |  |
| ingress.labels | object | `{}` |  |
| ingress.pathType | string | `"ImplementationSpecific"` |  |
| jx.imagePullSecrets | list | `[]` |  |
| jx.releaseCRD | bool | `true` |  |
| jxRequirements.ingress.annotations | object | `{}` |  |
| jxRequirements.ingress.apiVersion | string | `"networking.k8s.io/v1"` |  |
| jxRequirements.ingress.domain | string | `""` |  |
| jxRequirements.ingress.externalDNS | bool | `false` |  |
| jxRequirements.ingress.namespaceSubDomain | string | `"-jx."` |  |
| jxRequirements.ingress.serviceType | string | `""` |  |
| jxRequirements.ingress.tls.email | string | `""` |  |
| jxRequirements.ingress.tls.enabled | bool | `false` |  |
| jxRequirements.ingress.tls.production | bool | `false` |  |
| jxRequirements.ingress.tls.secretName | string | `""` |  |
| keda.annotations | object | `{}` |  |
| keda.coolDown | int | `30` |  |
| keda.cron.end | string | `"15 15 * * *"` |  |
| keda.cron.start | string | `"00 15 * * *"` |  |
| keda.cron.timeZone | string | `"Europe/Madrid"` |  |
| keda.enabled | bool | `false` |  |
| keda.extraTriggers | object | `{}` |  |
| keda.interval | int | `30` |  |
| key | string | `"key_file"` |  |
| knativeDeploy | bool | `false` |  |
| livenessProbe.initialDelaySeconds | int | `60` |  |
| livenessProbe.periodSeconds | int | `10` |  |
| livenessProbe.successThreshold | int | `1` |  |
| livenessProbe.timeoutSeconds | int | `1` |  |
| podSecurityContext | object | `{}` |  |
| probePath | string | `"/"` |  |
| readinessProbe.failureThreshold | int | `1` |  |
| readinessProbe.periodSeconds | int | `10` |  |
| readinessProbe.successThreshold | int | `1` |  |
| readinessProbe.timeoutSeconds | int | `1` |  |
| replicaCount | int | `1` |  |
| resources | object | `{}` |  |
| securityContext | object | `{}` |  |
| service.annotations | list | `[]` |  |
| service.externalPort | int | `8088` |  |
| service.internalPort | int | `8088` |  |
| service.name | string | `"gorush"` |  |
| service.type | string | `"ClusterIP"` |  |
| serviceAccount.annotations | object | `{}` |  |
| serviceAccount.enabled | bool | `true` |  |
| serviceAccount.name | string | `""` |  |
| serviceAccount.tokenAutomount | bool | `false` |  |

## Brands

One gorush is deployed for each entry of `brand`. To stop deploying one and keep its configuration:

```yaml
brand:
  homecare:
    enabled: false
```

----------------------------------------------
Autogenerated from chart metadata using [helm-docs v1.11.3](https://github.com/norwoodj/helm-docs/releases/v1.11.3)
