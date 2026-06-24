const API_BASE = import.meta.env.VITE_API_URL || 'http://localhost:8080'

export async function fetchStudents() {
  const res = await fetch(`${API_BASE}/students`)
  if (!res.ok) throw new Error('fetch students failed')
  return res.json()
}

export async function fetchStudent(roll) {
  const res = await fetch(`${API_BASE}/students/${roll}`)
  if (!res.ok) throw new Error('student not found')
  return res.json()
}

export async function createStudent(payload) {
  const res = await fetch(`${API_BASE}/students`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  })
  if (!res.ok) throw new Error('create failed')
  return res.json()
}

export async function deleteStudent(roll) {
  const res = await fetch(`${API_BASE}/students/${roll}`, { method: 'DELETE' })
  if (!res.ok && res.status !== 204) throw new Error('delete failed')
  return true
}

export async function updateMarks(roll, marks) {
  const res = await fetch(`${API_BASE}/students/${roll}/marks`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ marks }),
  })
  if (!res.ok) throw new Error('update failed')
  return res.json()
}

export default { fetchStudents, fetchStudent, createStudent, deleteStudent, updateMarks }
