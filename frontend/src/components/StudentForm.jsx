import { useState } from 'react'
import { createStudent } from '../api'

export default function StudentForm({ onAdded }) {
  const [name, setName] = useState('')
  const [roll, setRoll] = useState('')
  const [marks, setMarks] = useState('')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState(null)

  async function submit(e) {
    e.preventDefault()
    setError(null)
    setLoading(true)
    try {
      await createStudent({ name, roll_no: Number(roll), marks: Number(marks) })
      setName('')
      setRoll('')
      setMarks('')
      onAdded && onAdded()
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  return (
    <form onSubmit={submit} className="student-form">
      <h3>Add Student</h3>
      <label>
        Name
        <input value={name} onChange={(e) => setName(e.target.value)} required />
      </label>
      <label>
        Roll No
        <input value={roll} onChange={(e) => setRoll(e.target.value)} required type="number" />
      </label>
      <label>
        Marks
        <input value={marks} onChange={(e) => setMarks(e.target.value)} required type="number" step="0.1" />
      </label>
      <button type="submit" disabled={loading}>{loading ? 'Adding...' : 'Add'}</button>
      {error && <div className="error">{error}</div>}
    </form>
  )
}
