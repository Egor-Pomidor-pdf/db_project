// Node 20+, no npm dependencies. Run from any directory.
import { randomBytes } from 'node:crypto'
import { spawnSync } from 'node:child_process'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'

process.chdir(fileURLToPath(new URL('../', import.meta.url)))
const namespace = 'friend-net'
const apps = ['identity-service', 'logistic-gateway', 'order-service', 'analytic-service',
  'order-analytic-service', 'payment-mock', 'identity-service-frontend']
const flags = process.argv.slice(2)
const skipBuild = flags.includes('--skip-build')
const buildOnly = flags.includes('--build-only')
const secretsOnly = flags.includes('--secrets-only')

function run(program, args, { input, capture = false } = {}) {
  const result = spawnSync(program, args, {
    encoding: 'utf8', input,
    stdio: [input ? 'pipe' : 'ignore', capture ? 'pipe' : 'inherit', 'inherit'],
  })
  if (result.error) throw result.error
  if (result.status !== 0) throw new Error([program, ...args].join(' ') + ' failed')
  return result.stdout?.trim()
}

const kube = (...args) => run('kubectl', ['-n', namespace, ...args])
const get = (...args) => run('kubectl', ['-n', namespace, ...args], { capture: true })
const apply = (...paths) => kube('apply', ...paths.flatMap(p => ['-f', 'k8s/' + p]))
const ready = resource => kube('rollout', 'status', resource, '--timeout=360s')

function build(context) {
  const images = apps.map(app => app + ':local')
  for (const app of apps) {
    const standalone = ['order-analytic-service', 'identity-service-frontend'].includes(app)
    run('docker', ['build', '-t', app + ':local', '-f', app + '/Dockerfile', standalone ? app : '.'])
  }
  if (context.startsWith('kind-')) {
    run('kind', ['load', 'docker-image', '--name', context.slice(5), ...images])
  } else if (context === 'minikube') {
    for (const image of images) run('minikube', ['image', 'load', '--overwrite=true', image])
  }
}

function ensureSecrets() {
  const key = () => randomBytes(32).toString('hex')
  const scanners = JSON.stringify({
    [key()]: '10000000-0000-4000-8000-000000000001',
    [key()]: '20000000-0000-4000-8000-000000000001',
    [key()]: '20000000-0000-4000-8000-000000000002',
  })
  const secrets = {
    'postgres-admin': { PGPASSWORD: process.env.K8S_POSTGRES_PASSWORD || key() },
    'identity-service-secrets': { POSTGRES_PASSWORD: key(), JWT_SECRET: key(), JWT_REFRESH_SECRET: key() },
    'order-service-secrets': { PGPASSWORD: key() },
    'logistic-gateway-secrets': { PGPASSWORD: key(), SCANNER_KEYS: scanners },
    'logistics-internal': { LOGISTICS_INTERNAL_KEY: key() },
    'analytic-service-secrets': { CLICKHOUSE_USERNAME: 'analytics_app', CLICKHOUSE_PASSWORD: key() },
    'order-analytics-reader': { PGPASSWORD: key(), ORDER_ANALYTICS_KEY: key() },
    'order-analytics-refresh': { PGPASSWORD: key() },
  }
  for (const [name, stringData] of Object.entries(secrets)) {
    const keys = get('get', 'secret', name, '--ignore-not-found',
      '-o', 'go-template=found {{range $k,$v := .data}}{{if $v}}{{$k}} {{end}}{{end}}')
    if (keys) {
      const missing = Object.keys(stringData).filter(k => !keys.split(' ').includes(k))
      if (missing.length) throw new Error('Missing keys in Secret ' + name + ': ' + missing.join(', '))
      continue
    }
    if (name === 'postgres-admin' && !process.env.K8S_POSTGRES_PASSWORD &&
        get('get', 'pvc', 'postgres-pvc', '--ignore-not-found', '-o', 'name')) {
      throw new Error('Existing postgres-pvc. Supply its current postgres password in K8S_POSTGRES_PASSWORD.')
    }
    // Never pass secret values in process arguments or save them in last-applied annotations.
    const input = JSON.stringify({ apiVersion: 'v1', kind: 'Secret', type: 'Opaque',
      metadata: { namespace, name }, stringData })
    run('kubectl', ['create', '-f', '-'], { input })
  }
}

function sqlConfig() {
  const dir = 'order-service/internal/infrastructure/storage/'
  const data = {
    'bootstrap.sql': readFileSync('k8s/infra/postgres/bootstrap.sql', 'utf8'),
    'logistics.sql': readFileSync('logistic-gateway/internal/infrastructure/migrations/schema.sql', 'utf8'),
  }
  for (const file of ['schema.sql', 'install-analytics.sql', 'analytics.sql', 'analytics-indexes.sql', 'refresh-analytics.sql']) {
    data[file] = readFileSync(dir + file, 'utf8')
  }
  const input = JSON.stringify({ apiVersion: 'v1', kind: 'ConfigMap',
    metadata: { namespace, name: 'database-scripts' }, data })
  run('kubectl', ['apply', '-f', '-'], { input })
}

function job(path) {
  const name = get('create', '-f', 'k8s/' + path, '-o', 'name')
  console.log('Waiting for', name)
  try {
    kube('wait', '--for=condition=complete', name, '--timeout=300s')
  } catch (error) {
    console.error('Inspect with kubectl -n ' + namespace + ' logs ' + name)
    throw error
  }
}

function deploy() {
  if (flags.length > 1 || (flags.length && !skipBuild && !buildOnly && !secretsOnly)) {
    throw new Error('Usage: node k8s/deploy.mjs [--build-only | --skip-build | --secrets-only]')
  }
  if (buildOnly) return build('')
  const context = run('kubectl', ['config', 'current-context'], { capture: true })
  console.log('Context:', context, 'namespace:', namespace)
  run('kubectl', ['version'])
  if (!skipBuild && !secretsOnly) build(context)
  apply('namespace.yaml')
  ensureSecrets()
  if (secretsOnly) return
  sqlConfig()
  apply('analytic-service/configmap.yaml', 'identity-service/configmap.yaml')
  apply('infra/postgres', 'infra/redis', 'infra/kafka', 'infra/clickhouse')
  for (const name of ['statefulset/postgres', 'deployment/redis', 'statefulset/kafka', 'statefulset/clickhouse']) ready(name)
  job('jobs/databases.yaml')
  job('jobs/topics.yaml')
  job('identity-service/migration-job.yaml')
  apply('identity-service/service.yaml', 'identity-service/deployment.yaml',
    'logistic-gateway', 'order-service', 'payment-mock', 'analytic-service',
    'order-analytic-service', 'identity-service-frontend', 'traefik')
  // Re-read environment variables and locally rebuilt :local images on repeat deployments.
  for (const app of [...apps, 'traefik']) kube('rollout', 'restart', 'deployment/' + app)
  for (const app of [...apps, 'traefik']) ready('deployment/' + app)
  kube('get', 'pods,svc,cronjobs')
  console.log('kubectl -n friend-net port-forward svc/traefik 8080:80')
}

try {
  deploy()
} catch (error) {
  console.error(error.message)
  process.exitCode = 1
}
