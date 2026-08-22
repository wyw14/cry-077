export type ApiError = {
  code: string
  message: string
  fields: Array<{ field: string; message: string }>
  request_id: string
}

type RequestOptions = {
  method?: string
  body?: unknown
  idempotent?: boolean
}

const actorHeaders = {
  'X-Actor-ID': 'usr_demo_researcher',
  'X-Actor-Role': 'researcher',
  'X-Actor-Name': '林研',
  'X-Project-IDs': 'prj_demo_oracle',
}

export async function request<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const headers: Record<string, string> = { ...actorHeaders, 'Content-Type': 'application/json' }
  if (options.idempotent) headers['Idempotency-Key'] = crypto.randomUUID()
  const response = await fetch(`/api/v1${path}`, {
    method: options.method ?? 'GET',
    headers,
    body: options.body === undefined ? undefined : JSON.stringify(options.body),
  })
  const payload = await response.json()
  if (!response.ok) throw payload.error as ApiError
  return payload.data as T
}

