import { useState } from 'react';
import UsersTab from '../components/UsersTab';
import AddressesTab from '../components/AddressesTab';

type Tab = 'users' | 'addresses';

function Home() {
  const [activeTab, setActiveTab] = useState<Tab>('users');

  return (
    <div>
      <div className="border-b border-gray-200">
        <nav className="-mb-px flex space-x-8">
          <button
            onClick={() => setActiveTab('users')}
            className={`${
              activeTab === 'users'
                ? 'border-blue-500 text-blue-600'
                : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
            } whitespace-nowrap py-4 px-1 border-b-2 font-medium text-sm transition-colors`}
          >
            Users
          </button>
          <button
            onClick={() => setActiveTab('addresses')}
            className={`${
              activeTab === 'addresses'
                ? 'border-blue-500 text-blue-600'
                : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
            } whitespace-nowrap py-4 px-1 border-b-2 font-medium text-sm transition-colors`}
          >
            Addresses
          </button>
        </nav>
      </div>

      <div className="mt-6">
        {activeTab === 'users' ? <UsersTab /> : <AddressesTab />}
      </div>
    </div>
  );
}

export default Home;

