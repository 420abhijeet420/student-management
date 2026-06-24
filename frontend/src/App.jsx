import './App.css'
import StudentForm from './components/StudentForm'
import StudentList from './components/StudentList'

function App() {
  return (
    <div className="app-root">
      <header>
        <h1>Student Dashboard</h1>
      </header>
      <main>
        <div className="left">
          <StudentForm onAdded={() => window.dispatchEvent(new Event('students:reload'))} />
        </div>
        <div className="right">
          <StudentList />
        </div>
      </main>
    </div>
  )
}

export default App
