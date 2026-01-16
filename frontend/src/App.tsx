import { useState } from 'react'
import EventList from './components/EventList'

function App() {
  const [category, setCategory] = useState<string>('');

  return (
    <div className="container mx-auto p-4">
      <h1 className="text-3xl font-bold mb-6">Ticketmaster Clone</h1>
      
      <div className="mb-4">
        <label className="mr-2 font-semibold">Filter by Category:</label>
        <select 
          value={category} 
          onChange={(e) => setCategory(e.target.value)}
          className="border p-2 rounded"
        >
          <option value="">All</option>
          <option value="Music">Music</option>
          <option value="Sports">Sports</option>
        </select>
      </div>

      <EventList category={category} />
    </div>
  )
}

export default App