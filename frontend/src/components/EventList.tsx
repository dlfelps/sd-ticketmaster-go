import { useState, useEffect } from 'react';
import axios from 'axios';
import TicketList from './TicketList';

interface Event {
  id: number;
  name: string;
  description: string;
  category: string;
  date: string;
}

interface EventListProps {
  category?: string;
}

const EventList = ({ category }: EventListProps) => {
  const [events, setEvents] = useState<Event[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [selectedEventId, setSelectedEventId] = useState<number | null>(null);

  useEffect(() => {
    const fetchEvents = async () => {
      try {
        setLoading(true);
        const params = category ? { category } : {};
        const response = await axios.get('/events', { params });
        setEvents(response.data);
      } catch (err) {
        setError('Failed to fetch events');
        console.error(err);
      } finally {
        setLoading(false);
      }
    };

    fetchEvents();
  }, [category]);

  if (loading) return <div>Loading events...</div>;
  if (error) return <div className="text-red-500">{error}</div>;

  return (
    <div className="grid gap-4 grid-cols-1 md:grid-cols-2 lg:grid-cols-3">
      {events.map((event) => (
        <div key={event.id} className="border p-4 rounded shadow">
          <h2 className="text-xl font-bold">{event.name}</h2>
          <p className="text-gray-600">{new Date(event.date).toLocaleString()}</p>
          <p className="mt-2">{event.description}</p>
          <span className="inline-block bg-blue-100 text-blue-800 text-xs px-2 py-1 rounded mt-2">
            {event.category}
          </span>
          
          <button 
            onClick={() => setSelectedEventId(selectedEventId === event.id ? null : event.id)}
            className="block w-full mt-4 bg-gray-200 hover:bg-gray-300 text-gray-800 font-semibold py-2 px-4 rounded"
          >
            {selectedEventId === event.id ? 'Hide Tickets' : 'View Tickets'}
          </button>

          {selectedEventId === event.id && (
            <TicketList eventId={event.id} />
          )}
        </div>
      ))}
    </div>
  );
};

export default EventList;
