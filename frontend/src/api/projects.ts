import { api } from './client'
import type { Project, ProjectDetail, Task, TaskPriority, TaskStatus } from '../types'

export async function listProjects(): Promise<{ projects: Project[] }> {
  return api('/projects')
}

export async function createProject(body: {
  name: string
  description?: string
}): Promise<Project> {
  return api('/projects', { method: 'POST', body: JSON.stringify(body) })
}

export async function getProject(id: string): Promise<ProjectDetail> {
  return api(`/projects/${id}`)
}

export async function updateProject(
  id: string,
  body: { name?: string; description?: string | null },
): Promise<Project> {
  return api(`/projects/${id}`, { method: 'PATCH', body: JSON.stringify(body) })
}

export async function deleteProject(id: string): Promise<void> {
  await api(`/projects/${id}`, { method: 'DELETE' })
}

export async function listTasks(
  projectId: string,
  q?: { status?: TaskStatus; assignee?: string },
): Promise<{ tasks: Task[] }> {
  const sp = new URLSearchParams()
  if (q?.status) sp.set('status', q.status)
  if (q?.assignee) sp.set('assignee', q.assignee)
  const qs = sp.toString()
  return api(`/projects/${projectId}/tasks${qs ? `?${qs}` : ''}`)
}

export async function createTask(
  projectId: string,
  body: {
    title: string
    description?: string
    status?: TaskStatus
    priority?: TaskPriority
    assignee_id?: string | null
    due_date?: string | null
  },
): Promise<Task> {
  return api(`/projects/${projectId}/tasks`, {
    method: 'POST',
    body: JSON.stringify(body),
  })
}

export async function updateTask(
  id: string,
  body: Record<string, unknown>,
): Promise<Task> {
  return api(`/tasks/${id}`, { method: 'PATCH', body: JSON.stringify(body) })
}

export async function deleteTask(id: string): Promise<void> {
  await api(`/tasks/${id}`, { method: 'DELETE' })
}
