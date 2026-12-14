# Vault для Identity Service

## Установка

Из корня репозитория примените namespace приложения и установите Vault.

```sh
kubectl apply -f k8s/namespace.yaml
helm repo add hashicorp https://helm.releases.hashicorp.com
helm repo update
helm upgrade --install vault hashicorp/vault \
  --namespace vault --create-namespace \
  --values k8s/vault/vault-values.yaml
```

Для нового экземпляра Vault выполните инициализацию и сохраните выданные ключи и токен. После перезапуска Vault может потребоваться повторный unseal.

```sh
kubectl exec -n vault vault-0 -- vault operator init -key-shares=1 -key-threshold=1
kubectl exec -it -n vault vault-0 -- vault operator unseal
kubectl exec -n vault vault-0 -- vault status
```

## Роли и секреты

Скопируйте скрипт настройки и запустите его в pod Vault после входа с административным токеном.

```sh
kubectl cp k8s/vault/setup.sh vault/vault-0:/tmp/setup.sh
kubectl exec -it -n vault vault-0 -- sh
```

Внутри pod выполните `vault login`, затем `sh /tmp/setup.sh`. Скрипт включает KV v2 и Kubernetes auth, создаёт политики и роли для ServiceAccount `postgres` и `auth-service`. Роль `auth-service` используется Deployment и Job Identity Service.

Запишите секреты в Vault по командам, которые выводит скрипт. Для `secret/friend-net/postgres` укажите пользователя `postgres`, пароль и базу `identity_service`. Для `secret/friend-net/auth` укажите тот же пароль PostgreSQL и два независимых значения `jwt_secret` и `jwt_refresh_secret`.

Продолжите развёртывание по [инструкции Kubernetes](../start.md).
