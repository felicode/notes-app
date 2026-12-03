import { useEffect, useState, type FormEvent } from 'react'
import { createNote, deleteNote, listNotes, updateNote, type Note } from './api/notes'
import './App.css'

function App() {
  const [notes, setNotes] = useState<Note[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  // Form state: editingId === null means "creating a new note".
  const [title, setTitle] = useState('')
  const [body, setBody] = useState('')
  const [editingId, setEditingId] = useState<number | null>(null)
  const [saving, setSaving] = useState(false)

  const refresh = async () => {
    try {
      setNotes(await listNotes())
      setError('')
    } catch (err) {
      setError(String(err))
    }
  }

  // Initial load. State is only set in the promise callbacks, after the effect returns.
  useEffect(() => {
    let cancelled = false
    listNotes()
      .then((data) => !cancelled && setNotes(data))
      .catch((err) => !cancelled && setError(String(err)))
      .finally(() => !cancelled && setLoading(false))
    return () => {
      cancelled = true
    }
  }, [])

  const resetForm = () => {
    setTitle('')
    setBody('')
    setEditingId(null)
  }

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()
    if (!title.trim()) return
    setSaving(true)
    try {
      if (editingId === null) {
        await createNote(title, body)
      } else {
        await updateNote(editingId, title, body)
      }
      resetForm()
      await refresh()
    } catch (err) {
      setError(String(err))
    } finally {
      setSaving(false)
    }
  }

  const handleEdit = (note: Note) => {
    setEditingId(note.id)
    setTitle(note.title)
    setBody(note.body)
  }

  const handleDelete = async (id: number) => {
    if (!confirm('Delete this note?')) return
    try {
      await deleteNote(id)
      if (editingId === id) resetForm()
      await refresh()
    } catch (err) {
      setError(String(err))
    }
  }

  return (
    <main className="notes">
      <h1>Notes</h1>

      <form className="note-form" onSubmit={handleSubmit}>
        <input
          placeholder="Title"
          value={title}
          onChange={(e) => setTitle(e.target.value)}
          required
        />
        <textarea
          placeholder="Write something…"
          rows={4}
          value={body}
          onChange={(e) => setBody(e.target.value)}
        />
        <div className="actions">
          <button type="submit" disabled={saving || !title.trim()}>
            {editingId === null ? 'Add note' : 'Save changes'}
          </button>
          {editingId !== null && (
            <button type="button" className="secondary" onClick={resetForm}>
              Cancel
            </button>
          )}
        </div>
      </form>

      {error && <p className="error">{error}</p>}

      {loading ? (
        <p className="muted">Loading…</p>
      ) : notes.length === 0 ? (
        <p className="muted">No notes yet.</p>
      ) : (
        <ul className="note-list">
          {notes.map((note) => (
            <li key={note.id} className={note.id === editingId ? 'editing' : ''}>
              <h2>{note.title}</h2>
              {note.body && <p>{note.body}</p>}
              <div className="actions">
                <button type="button" className="secondary" onClick={() => handleEdit(note)}>
                  Edit
                </button>
                <button type="button" className="danger" onClick={() => handleDelete(note.id)}>
                  Delete
                </button>
              </div>
            </li>
          ))}
        </ul>
      )}
    </main>
  )
}

export default App
