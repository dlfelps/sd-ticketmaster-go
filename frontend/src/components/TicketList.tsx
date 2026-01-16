import { useState, useEffect } from 'react';
import axios from 'axios';

interface Ticket {
  id: number;
  event_id: number;
  seat_number: string;
  price: number;
  status: string;
}

interface TicketListProps {
  eventId: number;
}

const TicketList = ({ eventId }: TicketListProps) => {
  const [tickets, setTickets] = useState<Ticket[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [reservation, setReservation] = useState<{ ticketId: number; expiresAt: string } | null>(null);
  const [purchaseStatus, setPurchaseStatus] = useState('');

  useEffect(() => {
    const fetchTickets = async () => {
      try {
        setLoading(true);
        const response = await axios.get(`/tickets?event_id=${eventId}`);
        setTickets(response.data);
      } catch (err) {
        setError('Failed to fetch tickets');
        console.error(err);
      } finally {
        setLoading(false);
      }
    };

    fetchTickets();
  }, [eventId]);

  const handleReserve = async (ticketId: number) => {
    try {
      setError('');
      const response = await axios.post('/bookings/reserve', {
        ticket_id: ticketId.toString(),
        user_id: 'user_123' // Hardcoded for PoC
      });
      setReservation({
        ticketId: ticketId,
        expiresAt: response.data.expires_at
      });
      // Optimistically update status
      setTickets(prev => prev.map(t => t.id === ticketId ? { ...t, status: 'RESERVED' } : t));
    } catch (err: any) {
      if (err.response && err.response.status === 409) {
        setError('Ticket already reserved by someone else');
        // Refresh tickets to see updated status
        const response = await axios.get(`/tickets?event_id=${eventId}`);
        setTickets(response.data);
      } else {
        setError('Reservation failed');
      }
    }
  };

  const handleConfirm = async () => {
    if (!reservation) return;
    try {
      await axios.post('/bookings/confirm', {
        ticket_id: reservation.ticketId.toString(),
        user_id: 'user_123',
        payment_token: 'tok_visa'
      });
      setPurchaseStatus('Purchase Confirmed!');
      setReservation(null);
      setTickets(prev => prev.map(t => t.id === reservation.ticketId ? { ...t, status: 'BOOKED' } : t));
    } catch (err) {
      setError('Confirmation failed');
    }
  };

  if (loading) return <div className="p-4">Loading tickets...</div>;

  return (
    <div className="mt-4 border-t pt-4">
      <h3 className="font-bold mb-2">Tickets</h3>
      {error && <div className="text-red-500 mb-2">{error}</div>}
      {purchaseStatus && <div className="text-green-600 font-bold mb-2">{purchaseStatus}</div>}
      
      {reservation && (
        <div className="bg-yellow-100 p-2 mb-4 rounded">
          <p>Ticket {reservation.ticketId} Reserved!</p>
          <p className="text-sm">Expires at: {new Date(reservation.expiresAt).toLocaleTimeString()}</p>
          <button 
            onClick={handleConfirm}
            className="bg-green-500 text-white px-4 py-2 rounded mt-2 hover:bg-green-600"
          >
            Confirm Purchase
          </button>
        </div>
      )}

      <div className="grid grid-cols-2 sm:grid-cols-3 gap-2">
        {tickets.map(ticket => (
          <div key={ticket.id} className={`p-2 border rounded text-center ${ticket.status !== 'AVAILABLE' ? 'bg-gray-100 opacity-50' : 'bg-white'}`}>
            <div className="font-semibold">{ticket.seat_number}</div>
            <div className="text-sm">${ticket.price}</div>
            <div className="text-xs uppercase mb-2">{ticket.status}</div>
            <button
              onClick={() => handleReserve(ticket.id)}
              disabled={ticket.status !== 'AVAILABLE' || reservation !== null}
              className="bg-blue-500 text-white text-xs px-2 py-1 rounded disabled:bg-gray-400"
            >
              Reserve
            </button>
          </div>
        ))}
      </div>
    </div>
  );
};

export default TicketList;
