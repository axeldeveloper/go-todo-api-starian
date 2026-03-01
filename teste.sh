#  1. Health check
curl -s http://localhost:8003/health | jq


#  2. Criar Task A
TASK_A=$(curl -s -X POST http://localhost:8003/api/v1/todos \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Configurar ambiente de desenvolvimento",
    "description": "Instalar Go, Docker e configurar variáveis de ambiente",
    "date": "2025-10-20T00:00:00Z"
  }')

echo $TASK_A | jq
TASK_A_ID=$(echo $TASK_A | jq -r '.id')
echo "Task A ID: $TASK_A_ID"

#  3. Criar Task B dependente da Task A 
TASK_B=$(curl -s -X POST http://localhost:8003/api/v1/todos \
  -H "Content-Type: application/json" \
  -d "{
    \"title\": \"Implementar autenticação\",
    \"description\": \"Criar endpoints de login e registro\",
    \"date\": \"2025-10-21T00:00:00Z\",
    \"depends_on_id\": \"$TASK_A_ID\"
  }")

echo $TASK_B | jq
TASK_B_ID=$(echo $TASK_B | jq -r '.id')
echo "Task B ID: $TASK_B_ID"

#  4. Criar Task C dependente da Task B 
TASK_C=$(curl -s -X POST http://localhost:8003/api/v1/todos \
  -H "Content-Type: application/json" \
  -d "{
    \"title\": \"Escrever testes de integração\",
    \"description\": \"Cobrir todos os endpoints com testes\",
    \"date\": \"2025-10-22T00:00:00Z\",
    \"depends_on_id\": \"$TASK_B_ID\"
  }")

echo $TASK_C | jq
TASK_C_ID=$(echo $TASK_C | jq -r '.id')
echo "Task C ID: $TASK_C_ID"

#  5. Listar todas
echo "\n=== Todas as tarefas ==="
curl -s http://localhost:8003/api/v1/todos | jq

#  6. Buscar Task A pelo ID
echo "\n=== Task A ==="
curl -s http://localhost:8003/api/v1/todos/$TASK_A_ID | jq

#  7. Atualizar data da Task A (+5 dias) → cascade em B e C
echo "\n=== Atualizar Task A para 25/10 (cascade em B: 26/10, C: 27/10) ==="
curl -s -X PUT http://localhost:8003/api/v1/todos/$TASK_A_ID \
  -H "Content-Type: application/json" \
  -d '{"date": "2025-10-25T00:00:00Z"}' | jq

#  8. Confirmar cascade nas dependentes
echo "\n=== Task B (deve estar em 26/10) ==="
curl -s http://localhost:8003/api/v1/todos/$TASK_B_ID | jq '.date'

echo "\n=== Task C (deve estar em 27/10) ==="
curl -s http://localhost:8003/api/v1/todos/$TASK_C_ID | jq '.date'

#  9. Marcar Task A como concluída
echo "\n=== Marcar Task A como concluída ==="
curl -s -X PUT http://localhost:8003/api/v1/todos/$TASK_A_ID \
  -H "Content-Type: application/json" \
  -d '{"done": true}' | jq '.done'

#  10. Tentar excluir Task A (deve falhar - tem dependentes)
echo "\n=== Tentar excluir Task A (esperado: 409 Conflict) ==="
curl -s -o /dev/null -w "%{http_code}" -X DELETE http://localhost:8003/api/v1/todos/$TASK_A_ID

#  11. Tentar criar dependência circular
echo "\n\n=== Dependência circular: A depender de C (esperado: 422) ==="
curl -s -X PUT http://localhost:8003/api/v1/todos/$TASK_A_ID \
  -H "Content-Type: application/json" \
  -d "{\"depends_on_id\": \"$TASK_C_ID\"}" | jq

#  12. Excluir na ordem certa (C → B → A) ─
echo "\n=== Excluir Task C ==="
curl -s -o /dev/null -w "%{http_code}" -X DELETE http://localhost:8003/api/v1/todos/$TASK_C_ID

echo "\n=== Excluir Task B ==="
curl -s -o /dev/null -w "%{http_code}" -X DELETE http://localhost:8003/api/v1/todos/$TASK_B_ID

echo "\n=== Excluir Task A ==="
curl -s -o /dev/null -w "%{http_code}" -X DELETE http://localhost:8003/api/v1/todos/$TASK_A_ID

#  13. Confirmar lista vazia ──
echo "\n\n=== Lista final (esperado: []) ==="
curl -s http://localhost:8003/api/v1/todos | jq