import { useState } from 'react'
import { Link } from 'react-router-dom'
import { useCreateProject, useDeleteProject, useProjects } from '../api/hooks'
import { EmptyState, Field, Spinner } from '../components/ui'

export function ProjectList() {
  const { data: projects, isLoading } = useProjects()
  const create = useCreateProject()
  const del = useDeleteProject()
  const [showForm, setShowForm] = useState(false)
  const [name, setName] = useState('')
  const [description, setDescription] = useState('')

  return (
    <div>
      <div className="mb-5 flex items-center justify-between">
        <h1 className="text-xl font-semibold tracking-tight">Projects</h1>
        <button className="btn-primary" onClick={() => setShowForm((v) => !v)}>
          New project
        </button>
      </div>

      {showForm && (
        <form
          className="card mb-5 flex flex-col gap-4 p-5 sm:flex-row sm:items-end"
          onSubmit={(e) => {
            e.preventDefault()
            create.mutate(
              { name, description },
              {
                onSuccess: () => {
                  setName('')
                  setDescription('')
                  setShowForm(false)
                },
              },
            )
          }}
        >
          <div className="flex-1">
            <Field label="Name">
              <input className="input" required value={name} onChange={(e) => setName(e.target.value)} autoFocus />
            </Field>
          </div>
          <div className="flex-[2]">
            <Field label="Description (optional)">
              <input className="input" value={description} onChange={(e) => setDescription(e.target.value)} />
            </Field>
          </div>
          <button className="btn-primary" type="submit" disabled={create.isPending}>
            Create
          </button>
        </form>
      )}

      {isLoading ? (
        <div className="flex justify-center py-12"><Spinner /></div>
      ) : !projects?.length ? (
        <EmptyState title="No projects yet" hint="Create a project to start designing enclosures." />
      ) : (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {projects.map((p) => (
            <Link key={p.id} to={`/projects/${p.id}`} className="card group p-5 transition-colors hover:border-accent/40">
              <div className="flex items-start justify-between">
                <h2 className="font-medium group-hover:text-accent">{p.name}</h2>
                <button
                  className="text-xs text-muted opacity-0 transition-opacity hover:text-critical group-hover:opacity-100"
                  onClick={(e) => {
                    e.preventDefault()
                    if (confirm(`Delete project "${p.name}" and all its designs?`)) del.mutate(p.id)
                  }}
                >
                  Delete
                </button>
              </div>
              <p className="mt-1 line-clamp-2 text-sm text-muted">{p.description || 'No description'}</p>
              <p className="mt-3 text-xs text-muted">
                Updated {new Date(p.updated_at).toLocaleDateString()}
              </p>
            </Link>
          ))}
        </div>
      )}
    </div>
  )
}
