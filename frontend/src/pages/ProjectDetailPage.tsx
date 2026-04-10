import { useCallback, useEffect, useMemo, useState } from 'react'
import {
  Alert,
  Box,
  Button,
  Chip,
  CircularProgress,
  Container,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  FormControl,
  InputLabel,
  MenuItem,
  Select,
  Stack,
  TextField,
  Typography,
  IconButton,
  Snackbar,
  useMediaQuery,
} from '@mui/material'
import AddIcon from '@mui/icons-material/Add'
import EditOutlinedIcon from '@mui/icons-material/EditOutlined'
import DeleteOutlinedIcon from '@mui/icons-material/DeleteOutlined'
import ArrowBackIcon from '@mui/icons-material/ArrowBack'
import SettingsOutlinedIcon from '@mui/icons-material/SettingsOutlined'
import { useNavigate, useParams } from 'react-router-dom'
import * as projectsApi from '../api/projects'
import * as usersApi from '../api/users'
import type { ProjectDetail, Task, TaskPriority, TaskStatus, User } from '../types'
import { formatApiError } from '../api/client'
import { useAuth } from '../auth/AuthContext'

const STATUSES: TaskStatus[] = ['todo', 'in_progress', 'done']
const PRIORITIES: TaskPriority[] = ['low', 'medium', 'high']

function asTaskArray(v: unknown): Task[] {
  return Array.isArray(v) ? (v as Task[]) : []
}

function asUserArray(v: unknown): User[] {
  return Array.isArray(v) ? (v as User[]) : []
}

function statusLabel(s: TaskStatus) {
  switch (s) {
    case 'todo':
      return 'To do'
    case 'in_progress':
      return 'In progress'
    case 'done':
      return 'Done'
    default:
      return s
  }
}

export function ProjectDetailPage() {
  const { id } = useParams<{ id: string }>()
  const nav = useNavigate()
  const { user } = useAuth()
  const wide = useMediaQuery('(min-width:900px)')

  const [detail, setDetail] = useState<ProjectDetail | null>(null)
  const [tasks, setTasks] = useState<Task[]>([])
  const [users, setUsers] = useState<User[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [filterStatus, setFilterStatus] = useState<TaskStatus | ''>('')
  const [filterAssignee, setFilterAssignee] = useState<string>('')
  const [toast, setToast] = useState<string | null>(null)

  const [taskOpen, setTaskOpen] = useState(false)
  const [editing, setEditing] = useState<Task | null>(null)
  const [tTitle, setTTitle] = useState('')
  const [tDesc, setTDesc] = useState('')
  const [tStatus, setTStatus] = useState<TaskStatus>('todo')
  const [tPriority, setTPriority] = useState<TaskPriority>('medium')
  const [tAssignee, setTAssignee] = useState<string>('')
  const [tDue, setTDue] = useState('')
  const [savingTask, setSavingTask] = useState(false)
  const [taskFormErr, setTaskFormErr] = useState<string | null>(null)

  const [projectDialogOpen, setProjectDialogOpen] = useState(false)
  const [pName, setPName] = useState('')
  const [pDesc, setPDesc] = useState('')
  const [savingProject, setSavingProject] = useState(false)
  const [projectFormErr, setProjectFormErr] = useState<string | null>(null)

  const isOwner = Boolean(user && detail && user.id === detail.owner_id)

  const loadUsers = useCallback(async () => {
    try {
      const r = await usersApi.listUsers()
      setUsers(asUserArray(r.users))
    } catch {
      /* non-fatal */
    }
  }, [])

  const fetchTasks = useCallback(async () => {
    if (!id) return
    const r = await projectsApi.listTasks(id, {
      status: filterStatus || undefined,
      assignee: filterAssignee || undefined,
    })
    setTasks(asTaskArray(r.tasks))
  }, [id, filterStatus, filterAssignee])

  const loadDetail = useCallback(async () => {
    if (!id) return
    setLoading(true)
    setError(null)
    try {
      const d = await projectsApi.getProject(id)
      setDetail(d)
      setTasks(asTaskArray(d.tasks))
    } catch (e) {
      setError(formatApiError(e))
    } finally {
      setLoading(false)
    }
  }, [id])

  useEffect(() => {
    void loadDetail()
    void loadUsers()
  }, [loadDetail, loadUsers])

  useEffect(() => {
    if (!id || loading) return
    void (async () => {
      try {
        await fetchTasks()
      } catch (e) {
        setToast(formatApiError(e))
      }
    })()
  }, [id, filterStatus, filterAssignee, fetchTasks, loading])

  const grouped = useMemo(() => {
    const g: Record<TaskStatus, Task[]> = { todo: [], in_progress: [], done: [] }
    const list = asTaskArray(tasks)
    for (const t of list) {
      g[t.status].push(t)
    }
    return g
  }, [tasks])

  function openNewTask() {
    setEditing(null)
    setTTitle('')
    setTDesc('')
    setTStatus('todo')
    setTPriority('medium')
    setTAssignee('')
    setTDue('')
    setTaskFormErr(null)
    setTaskOpen(true)
  }

  function openEditTask(t: Task) {
    setEditing(t)
    setTTitle(t.title)
    setTDesc(t.description || '')
    setTStatus(t.status)
    setTPriority(t.priority)
    setTAssignee(t.assignee_id || '')
    setTDue(t.due_date || '')
    setTaskFormErr(null)
    setTaskOpen(true)
  }

  async function saveTask() {
    if (!id) return
    setTaskFormErr(null)
    if (!tTitle.trim()) {
      setTaskFormErr('Title is required')
      return
    }
    setSavingTask(true)
    try {
      if (editing) {
        const body: Record<string, unknown> = {
          title: tTitle.trim(),
          description: tDesc.trim() || null,
          status: tStatus,
          priority: tPriority,
          due_date: tDue.trim() || null,
        }
        body.assignee_id = tAssignee ? tAssignee : null
        const updated = await projectsApi.updateTask(editing.id, body)
        setTasks((prev) => prev.map((x) => (x.id === updated.id ? updated : x)))
      } else {
        const created = await projectsApi.createTask(id, {
          title: tTitle.trim(),
          description: tDesc.trim() || undefined,
          status: tStatus,
          priority: tPriority,
          assignee_id: tAssignee || null,
          due_date: tDue.trim() || null,
        })
        setTasks((prev) => [...prev, created])
      }
      setTaskOpen(false)
    } catch (e) {
      setTaskFormErr(formatApiError(e))
    } finally {
      setSavingTask(false)
    }
  }

  async function removeTask(t: Task) {
    if (!window.confirm(`Delete “${t.title}”?`)) return
    const prev = tasks
    setTasks((x) => x.filter((k) => k.id !== t.id))
    try {
      await projectsApi.deleteTask(t.id)
    } catch (e) {
      setTasks(prev)
      setToast(formatApiError(e))
    }
  }

  function openProjectSettings() {
    if (!detail) return
    setPName(detail.name)
    setPDesc(detail.description || '')
    setProjectFormErr(null)
    setProjectDialogOpen(true)
  }

  async function saveProjectSettings() {
    if (!id || !detail) return
    setProjectFormErr(null)
    if (!pName.trim()) {
      setProjectFormErr('Name is required')
      return
    }
    setSavingProject(true)
    try {
      const p = await projectsApi.updateProject(id, {
        name: pName.trim(),
        description: pDesc.trim() ? pDesc.trim() : null,
      })
      setDetail((d) =>
        d
          ? {
              ...d,
              name: p.name,
              description: p.description,
            }
          : null,
      )
      setProjectDialogOpen(false)
    } catch (e) {
      setProjectFormErr(formatApiError(e))
    } finally {
      setSavingProject(false)
    }
  }

  async function removeProject() {
    if (!id || !detail) return
    if (
      !window.confirm(
        `Delete project “${detail.name}” and all of its tasks? This cannot be undone.`,
      )
    ) {
      return
    }
    try {
      await projectsApi.deleteProject(id)
      nav('/projects', { replace: true })
    } catch (e) {
      setToast(formatApiError(e))
    }
  }

  async function onStatusChange(t: Task, e: { target: { value: unknown } }) {
    const next = e.target.value as TaskStatus
    if (next === t.status) return
    const prev = tasks
    setTasks((list) => list.map((x) => (x.id === t.id ? { ...x, status: next } : x)))
    try {
      const updated = await projectsApi.updateTask(t.id, { status: next })
      setTasks((list) => list.map((x) => (x.id === updated.id ? updated : x)))
    } catch (err) {
      setTasks(prev)
      setToast(formatApiError(err))
    }
  }

  function userLabel(uid: string) {
    const u = users.find((x) => x.id === uid)
    return u ? `${u.name} (${u.email})` : uid.slice(0, 8) + '…'
  }

  if (!id) return null

  if (loading) {
    return (
      <Box sx={{ display: 'flex', justifyContent: 'center', py: 8 }}>
        <CircularProgress />
      </Box>
    )
  }

  if (error || !detail) {
    return (
      <Container sx={{ py: 4 }}>
        <Alert severity="error">{error || 'Not found'}</Alert>
        <Button sx={{ mt: 2 }} onClick={() => nav('/projects')}>
          Back to projects
        </Button>
      </Container>
    )
  }

  const renderTask = (t: Task) => (
    <Box
      key={t.id}
      sx={{
        p: 1.5,
        borderRadius: 2,
        border: 1,
        borderColor: 'divider',
        bgcolor: 'background.paper',
      }}
    >
      <Stack spacing={1}>
        <Stack direction="row" sx={{ alignItems: 'flex-start', justifyContent: 'space-between', gap: 1 }}>
          <Box sx={{ minWidth: 0 }}>
            <Typography sx={{ fontWeight: 600, wordBreak: 'break-word' }}>
              {t.title}
            </Typography>
            {t.description && (
              <Typography variant="body2" color="text.secondary" sx={{ mt: 0.5 }}>
                {t.description}
              </Typography>
            )}
          </Box>
          <Stack direction="row">
            <IconButton size="small" aria-label="edit task" onClick={() => openEditTask(t)}>
              <EditOutlinedIcon fontSize="small" />
            </IconButton>
            {(user?.id === detail.owner_id || user?.id === t.creator_id) && (
              <IconButton size="small" aria-label="delete task" onClick={() => void removeTask(t)}>
                <DeleteOutlinedIcon fontSize="small" />
              </IconButton>
            )}
          </Stack>
        </Stack>
        <Stack direction="row" sx={{ gap: 1, flexWrap: 'wrap', alignItems: 'center' }}>
          <FormControl size="small" sx={{ minWidth: 140 }}>
            <InputLabel id={`st-${t.id}`}>Status</InputLabel>
            <Select
              labelId={`st-${t.id}`}
              label="Status"
              value={t.status}
              onChange={(ev) => void onStatusChange(t, ev)}
            >
              {STATUSES.map((s) => (
                <MenuItem key={s} value={s}>
                  {statusLabel(s)}
                </MenuItem>
              ))}
            </Select>
          </FormControl>
          <Chip size="small" label={t.priority} variant="outlined" />
          {t.assignee_id && <Chip size="small" label={`Assignee: ${userLabel(t.assignee_id)}`} />}
          {t.due_date && <Chip size="small" label={`Due ${t.due_date}`} variant="outlined" />}
        </Stack>
      </Stack>
    </Box>
  )

  return (
    <Container maxWidth="lg" sx={{ py: 3 }}>
      <Button startIcon={<ArrowBackIcon />} onClick={() => nav('/projects')} sx={{ mb: 2 }}>
        Projects
      </Button>
      <Stack
        direction="row"
        sx={{
          mb: 2,
          alignItems: 'flex-start',
          justifyContent: 'space-between',
          gap: 2,
          flexWrap: 'wrap',
        }}
      >
        <Box sx={{ minWidth: 0 }}>
          <Typography variant="h5" sx={{ fontWeight: 700, wordBreak: 'break-word' }}>
            {detail.name}
          </Typography>
          {detail.description && (
            <Typography color="text.secondary" sx={{ mt: 0.5 }}>
              {detail.description}
            </Typography>
          )}
        </Box>
        <Stack direction="row" spacing={1} sx={{ flexWrap: 'wrap' }}>
          {isOwner && (
            <>
              <Button
                startIcon={<SettingsOutlinedIcon />}
                variant="outlined"
                onClick={openProjectSettings}
              >
                Project settings
              </Button>
              <Button variant="outlined" color="error" onClick={() => void removeProject()}>
                Delete project
              </Button>
            </>
          )}
          <Button startIcon={<AddIcon />} variant="contained" onClick={openNewTask}>
            Add task
          </Button>
        </Stack>
      </Stack>

      <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2} sx={{ mb: 2 }}>
        <FormControl size="small" sx={{ minWidth: 180 }}>
          <InputLabel id="f-st">Filter status</InputLabel>
          <Select
            labelId="f-st"
            label="Filter status"
            value={filterStatus}
            onChange={(e) => setFilterStatus(e.target.value as TaskStatus | '')}
          >
            <MenuItem value="">All</MenuItem>
            {STATUSES.map((s) => (
              <MenuItem key={s} value={s}>
                {statusLabel(s)}
              </MenuItem>
            ))}
          </Select>
        </FormControl>
        <FormControl size="small" sx={{ minWidth: 220 }}>
          <InputLabel id="f-as">Filter assignee</InputLabel>
          <Select
            labelId="f-as"
            label="Filter assignee"
            value={filterAssignee}
            onChange={(e) => setFilterAssignee(e.target.value)}
          >
            <MenuItem value="">All</MenuItem>
            {users.map((u) => (
              <MenuItem key={u.id} value={u.id}>
                {u.name}
              </MenuItem>
            ))}
          </Select>
        </FormControl>
      </Stack>

      {asTaskArray(tasks).length === 0 && (
        <Alert severity="info" sx={{ mb: 2 }}>
          No tasks match these filters. Add a task or clear filters.
        </Alert>
      )}

      {wide ? (
        <Stack direction="row" spacing={2} sx={{ alignItems: 'flex-start', overflowX: 'auto', pb: 1 }}>
          {STATUSES.map((s) => (
            <Box key={s} sx={{ flex: '1 1 260px', minWidth: 260 }}>
              <Typography variant="subtitle2" color="text.secondary" sx={{ mb: 1 }}>
                {statusLabel(s)} ({grouped[s].length})
              </Typography>
              <Stack spacing={1.5}>{grouped[s].map(renderTask)}</Stack>
            </Box>
          ))}
        </Stack>
      ) : (
        <Stack spacing={1.5}>{asTaskArray(tasks).map(renderTask)}</Stack>
      )}

      <Dialog open={taskOpen} onClose={() => !savingTask && setTaskOpen(false)} fullWidth maxWidth="sm">
        <DialogTitle>{editing ? 'Edit task' : 'New task'}</DialogTitle>
        <DialogContent>
          {taskFormErr && (
            <Alert severity="error" sx={{ mb: 2 }}>
              {taskFormErr}
            </Alert>
          )}
          <Stack spacing={2} sx={{ mt: 1 }}>
            <TextField label="Title" fullWidth value={tTitle} onChange={(e) => setTTitle(e.target.value)} autoFocus />
            <TextField
              label="Description"
              fullWidth
              multiline
              minRows={2}
              value={tDesc}
              onChange={(e) => setTDesc(e.target.value)}
            />
            <FormControl fullWidth>
              <InputLabel id="dlg-st">Status</InputLabel>
              <Select
                labelId="dlg-st"
                label="Status"
                value={tStatus}
                onChange={(e) => setTStatus(e.target.value as TaskStatus)}
              >
                {STATUSES.map((x) => (
                  <MenuItem key={x} value={x}>
                    {statusLabel(x)}
                  </MenuItem>
                ))}
              </Select>
            </FormControl>
            <FormControl fullWidth>
              <InputLabel id="dlg-pr">Priority</InputLabel>
              <Select
                labelId="dlg-pr"
                label="Priority"
                value={tPriority}
                onChange={(e) => setTPriority(e.target.value as TaskPriority)}
              >
                {PRIORITIES.map((x) => (
                  <MenuItem key={x} value={x}>
                    {x}
                  </MenuItem>
                ))}
              </Select>
            </FormControl>
            <FormControl fullWidth>
              <InputLabel id="dlg-as">Assignee</InputLabel>
              <Select
                labelId="dlg-as"
                label="Assignee"
                value={tAssignee}
                onChange={(e) => setTAssignee(e.target.value)}
              >
                <MenuItem value="">Unassigned</MenuItem>
                {users.map((u) => (
                  <MenuItem key={u.id} value={u.id}>
                    {u.name} ({u.email})
                  </MenuItem>
                ))}
              </Select>
            </FormControl>
            <TextField
              label="Due date"
              type="date"
              fullWidth
              slotProps={{ inputLabel: { shrink: true } }}
              value={tDue}
              onChange={(e) => setTDue(e.target.value)}
            />
          </Stack>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setTaskOpen(false)} disabled={savingTask}>
            Cancel
          </Button>
          <Button variant="contained" onClick={() => void saveTask()} disabled={savingTask}>
            {savingTask ? 'Saving…' : 'Save'}
          </Button>
        </DialogActions>
      </Dialog>

      <Dialog
        open={projectDialogOpen}
        onClose={() => !savingProject && setProjectDialogOpen(false)}
        fullWidth
        maxWidth="sm"
      >
        <DialogTitle>Project settings</DialogTitle>
        <DialogContent>
          {projectFormErr && (
            <Alert severity="error" sx={{ mb: 2 }}>
              {projectFormErr}
            </Alert>
          )}
          <Stack spacing={2} sx={{ mt: 1 }}>
            <TextField
              label="Name"
              fullWidth
              value={pName}
              onChange={(e) => setPName(e.target.value)}
              autoFocus
            />
            <TextField
              label="Description"
              fullWidth
              multiline
              minRows={2}
              value={pDesc}
              onChange={(e) => setPDesc(e.target.value)}
              helperText="Leave empty to clear the description"
            />
          </Stack>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setProjectDialogOpen(false)} disabled={savingProject}>
            Cancel
          </Button>
          <Button variant="contained" onClick={() => void saveProjectSettings()} disabled={savingProject}>
            {savingProject ? 'Saving…' : 'Save'}
          </Button>
        </DialogActions>
      </Dialog>

      <Snackbar open={Boolean(toast)} autoHideDuration={5000} onClose={() => setToast(null)} message={toast || ''} />
    </Container>
  )
}
