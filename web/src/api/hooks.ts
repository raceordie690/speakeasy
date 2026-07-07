import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api, ApiError } from './client'
import type {
  BoxSpec, ChatMessage, CompareItem, Comparison, Design, Driver, DriverDraft,
  DriverParams, Project, SimResult, SimulateRequest, Suggestion, User, Variation,
} from './types'

export function useMe() {
  return useQuery<User>({
    queryKey: ['me'],
    queryFn: () => api<User>('GET', '/api/v1/auth/me'),
    retry: (count, err) => !(err instanceof ApiError && err.status === 401) && count < 2,
    staleTime: 60_000,
  })
}

export function useLogout() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: () => api<void>('POST', '/api/v1/auth/logout'),
    onSuccess: () => qc.clear(),
  })
}

export function useProjects() {
  return useQuery<Project[]>({
    queryKey: ['projects'],
    queryFn: () => api<Project[]>('GET', '/api/v1/projects'),
  })
}

export function useProject(id: string) {
  return useQuery<Project>({
    queryKey: ['projects', id],
    queryFn: () => api<Project>('GET', `/api/v1/projects/${id}`),
  })
}

export function useDrivers(q = '') {
  return useQuery<Driver[]>({
    queryKey: ['drivers', q],
    queryFn: () => api<Driver[]>('GET', `/api/v1/drivers?q=${encodeURIComponent(q)}`),
    staleTime: 60_000,
  })
}

export function useDesigns(projectId: string) {
  return useQuery<Design[]>({
    queryKey: ['designs', projectId],
    queryFn: () => api<Design[]>('GET', `/api/v1/projects/${projectId}/designs`),
  })
}

export function useDesign(id: string) {
  return useQuery<Design>({
    queryKey: ['design', id],
    queryFn: () => api<Design>('GET', `/api/v1/designs/${id}`),
  })
}

export function useVariations(designId: string) {
  return useQuery<Variation[]>({
    queryKey: ['variations', designId],
    queryFn: () => api<Variation[]>('GET', `/api/v1/designs/${designId}/variations`),
  })
}

export function useComparisons(projectId: string) {
  return useQuery<Comparison[]>({
    queryKey: ['comparisons', projectId],
    queryFn: () => api<Comparison[]>('GET', `/api/v1/projects/${projectId}/comparisons`),
  })
}

/** Live simulation for the design editor; params should be pre-debounced. */
export function useSimulate(req: SimulateRequest | null) {
  return useQuery<SimResult>({
    queryKey: ['simulate', req],
    queryFn: () => api<SimResult>('POST', '/api/v1/simulate', req),
    enabled: req !== null,
    placeholderData: (prev) => prev,
    staleTime: Infinity,
    retry: false,
  })
}

export function useCompare(variationIds: string[]) {
  return useQuery<{ items: CompareItem[] }>({
    queryKey: ['compare', variationIds],
    queryFn: () => api<{ items: CompareItem[] }>('POST', '/api/v1/compare', { variation_ids: variationIds }),
    enabled: variationIds.length >= 1,
    placeholderData: (prev) => prev,
  })
}

// ---- Mutations --------------------------------------------------------------

export function useCreateProject() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: { name: string; description?: string }) =>
      api<Project>('POST', '/api/v1/projects', body),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['projects'] }),
  })
}

export function useDeleteProject() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => api<void>('DELETE', `/api/v1/projects/${id}`),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['projects'] }),
  })
}

export function useCreateDesign(projectId: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: { name: string; driver_id: string; box: BoxSpec }) =>
      api<Design>('POST', `/api/v1/projects/${projectId}/designs`, body),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['designs', projectId] }),
  })
}

export function useUpdateDesign() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, ...body }: { id: string; name: string; driver_id: string; box: BoxSpec }) =>
      api<Design>('PATCH', `/api/v1/designs/${id}`, body),
    onSuccess: (design) => {
      qc.setQueryData(['design', design.id], design)
      qc.invalidateQueries({ queryKey: ['designs', design.project_id] })
    },
  })
}

export function useDeleteDesign(projectId: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => api<void>('DELETE', `/api/v1/designs/${id}`),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['designs', projectId] }),
  })
}

export function useCreateVariation(designId: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: { label: string; notes?: string; created_from_variation_id?: string }) =>
      api<Variation>('POST', `/api/v1/designs/${designId}/variations`, body),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['variations', designId] }),
  })
}

export function useDeleteVariation(designId: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => api<void>('DELETE', `/api/v1/variations/${id}`),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['variations', designId] }),
  })
}

export function useRestoreVariation(designId: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => api<Design>('POST', `/api/v1/variations/${id}/restore`),
    onSuccess: (design) => {
      qc.setQueryData(['design', design.id], design)
      qc.invalidateQueries({ queryKey: ['variations', designId] })
    },
  })
}

export function useFinalizeDesign() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ designId, variationId }: { designId: string; variationId: string | null }) =>
      api<Design>('POST', `/api/v1/designs/${designId}/finalize`, { variation_id: variationId }),
    onSuccess: (design) => {
      qc.setQueryData(['design', design.id], design)
      qc.invalidateQueries({ queryKey: ['designs', design.project_id] })
    },
  })
}

export function useCreateComparison(projectId: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: { name: string; variation_ids: string[] }) =>
      api<Comparison>('POST', `/api/v1/projects/${projectId}/comparisons`, body),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['comparisons', projectId] }),
  })
}

export function useDeleteComparison(projectId: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => api<void>('DELETE', `/api/v1/comparisons/${id}`),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['comparisons', projectId] }),
  })
}

export function useSuggest() {
  return useMutation({
    mutationFn: (body: { driver: DriverParams; box_type: 'sealed' | 'ported' }) =>
      api<{ suggestions: Suggestion[] }>('POST', '/api/v1/suggest', body),
  })
}

export function useAssistantStatus() {
  return useQuery<{ configured: boolean }>({
    queryKey: ['assistant-status'],
    queryFn: () => api<{ configured: boolean }>('GET', '/api/v1/assistant/status'),
    staleTime: Infinity,
  })
}

export function useExtractDatasheet() {
  return useMutation({
    mutationFn: async (source: { file?: File; url?: string }) => {
      if (source.file) {
        const form = new FormData()
        form.append('file', source.file)
        const resp = await fetch('/api/v1/assistant/extract', {
          method: 'POST',
          body: form,
          credentials: 'same-origin',
        })
        const data = await resp.json().catch(() => null)
        if (!resp.ok) {
          throw new Error(data?.error?.message ?? 'extraction failed')
        }
        return data as { extraction_id: string; draft: DriverDraft }
      }
      return api<{ extraction_id: string; draft: DriverDraft }>(
        'POST', '/api/v1/assistant/extract', { url: source.url },
      )
    },
  })
}

export function useAssistantChat() {
  return useMutation({
    mutationFn: (body: { messages: ChatMessage[]; design_context: unknown }) =>
      api<{ reply: string }>('POST', '/api/v1/assistant/chat', body),
  })
}

export function useCreateDriver() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: DriverParams & { name: string; manufacturer?: string }) =>
      api<Driver>('POST', '/api/v1/drivers', body),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['drivers'] }),
  })
}
