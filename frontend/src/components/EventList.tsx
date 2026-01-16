import { useState, useEffect } from 'react';
import axios from 'axios';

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
        </div>
      ))}
    </div>
  );
};

export default EventList;
