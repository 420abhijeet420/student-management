import { useEffect, useState } from 'react'
import { fetchStudents, deleteStudent, updateMarks } from '../api'

export default function StudentList() {
  const [students, setStudents] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(null)

  async function load() {
    setLoading(true)
    setError(null)
    try {
      const data = await fetchStudents()
      setStudents(data)
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => { load() }, [])
  useEffect(() => {
    const h = () => load()
    window.addEventListener('students:reload', h)
    return () => window.removeEventListener('students:reload', h)
  }, [])

  async function doDelete(roll) {
    if (!confirm('Delete student with roll ' + roll + '?')) return
    await deleteStudent(roll)
    load()
  }

  async function editMarks(roll) {
    const val = prompt('Enter marks for roll ' + roll)
    if (val === null) return
    const marks = Number(val)
    if (Number.isNaN(marks)) return alert('invalid number')
    await updateMarks(roll, marks)
    load()
  }

  if (loading) return <div>Loading...</div>
  if (error) return <div className="error">{error}</div>

  return (
    <div className="student-list">
      <h3>Students</h3>
      <table>
        <thead>
          <tr>
            <th>Roll</th>
            <th>Name</th>
            <th>Marks</th>
            <th>Grade</th>
            <th>Actions</th>
          </tr>
        </thead>
        <tbody>
          {students.map(s => (
            <tr key={s.roll_no}>
              <td>{s.roll_no}</td>
              <td>{s.name}</td>
              <td>{s.marks}</td>
              <td>{s.grade}</td>
              <td>
                <button onClick={() => editMarks(s.roll_no)}>Edit marks</button>
                <button onClick={() => doDelete(s.roll_no)}>Delete</button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}
