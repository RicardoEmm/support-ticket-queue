# Support Ticket Queue

API serverless de práctica para recibir tickets de soporte. La API acepta el ticket, lo envía a una cola y responde de inmediato; otra Lambda lo procesa de forma asíncrona. No guarda datos: el resultado se observa en CloudWatch Logs y en las métricas de la cola.

**Stack:** Go, AWS Lambda, API Gateway (HTTP API), SQS y Terraform.

## Cómo funciona

```text
Cliente → HTTP API → create-ticket → SQS (tickets) → process-ticket → logs
                                          │
                                          └── tras 3 intentos fallidos → SQS (tickets-dlq)
```

## Endpoints

| Método | Ruta           | Lambda          | Descripción                                          |
| ------ | -------------- | --------------- | ---------------------------------------------------- |
| GET    | `/health`      | `health`        | Verifica que la API responde                         |
| POST   | `/tickets`     | `create-ticket` | Recibe un ticket y lo envía a la cola (responde 202) |
| GET    | `/queue/stats` | `queue-stats`   | Mensajes aproximados en la cola y en la DLQ          |

`process-ticket` no tiene ruta HTTP: lo dispara SQS al llegar mensajes.

## Requisitos

- Go (la versión de `go.mod`)
- Terraform
- AWS CLI con credenciales configuradas
- Una cuenta de AWS

## Uso

**1. Compilar y empaquetar las Lambdas**

```bash
make build
```

Genera un zip por función en `dist/`.

**2. Desplegar**

```bash
cd infra/terraform
terraform init
terraform apply -var-file="envs/dev.tfvars"
```

Al terminar, Terraform muestra `api_url`, `health_url`, `queue_url` y `dlq_url`.

**3. Probar**

Verifica que la API responde:

```bash
curl https://<api-id>.execute-api.eu-west-1.amazonaws.com/dev/health
```

Envía un ticket (responde 202):

```bash
curl -i -X POST https://<api-id>.execute-api.eu-west-1.amazonaws.com/dev/tickets \
  -H "Content-Type: application/json" \
  -d '{
    "email": "ana@example.com",
    "subject": "No puedo iniciar sesión",
    "message": "Me aparece un error desde ayer",
    "priority": "high"
  }'
```

Revisa el procesamiento en los logs del consumidor:

```bash
aws logs tail /aws/lambda/ticket-queue-dev-process-ticket --follow --region <region>
```

Consulta el estado de las colas:

```bash
curl https://<api-id>.execute-api.eu-west-1.amazonaws.com/dev/queue/stats
```

**4. Probar reintentos y cola de fallidos**

Un asunto con el texto `[fail]` hace que el consumidor falle a propósito:

```bash
curl -i -X POST https://<api-id>.execute-api.eu-west-1.amazonaws.com/dev/tickets \
  -H "Content-Type: application/json" \
  -d '{"email": "ana@example.com", "subject": "[fail] prueba de reintentos"}'
```

SQS lo reintenta 3 veces, esperando 60 segundos entre cada intento, y después lo envía a la DLQ. Pasados unos 2 a 3 minutos, `/queue/stats` mostrará `1` en `deadLetterQueue.approximateMessages`.
