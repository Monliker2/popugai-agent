<script>
  import { ListKeys, AddKey, DeleteKey, ListConfiguredHosts, AssignKeyToHost } from '../wailsjs/go/main/App.js'

  let keys = [];
  let hosts = [];
  let errorMsg = '';
  let activeTab = 'keys';

  // Key operations
  let newKeyName = '';
  let newKeyPath = '';

  // Host operations
  let newHostPattern = '';
  let newHostKeyPath = '';

  async function loadData() {
    errorMsg = '';
    try {
      let k = await ListKeys();
      keys = k ? k : [];
      let h = await ListConfiguredHosts();
      hosts = h ? h : [];
    } catch (e) {
      errorMsg = e.toString();
    }
  }

  async function handleAddKey() {
    errorMsg = '';
    try {
      await AddKey(newKeyPath, newKeyName);
      newKeyName = '';
      newKeyPath = '';
      await loadData();
    } catch (e) {
      errorMsg = e.toString();
    }
  }

  async function handleDeleteKey(name) {
    errorMsg = '';
    try {
      await DeleteKey(name);
      await loadData();
    } catch (e) {
      errorMsg = e.toString();
    }
  }

  async function handleAssignKey() {
    errorMsg = '';
    try {
      await AssignKeyToHost(newHostPattern, newHostKeyPath);
      newHostPattern = '';
      newHostKeyPath = '';
      await loadData();
    } catch (e) {
      errorMsg = e.toString();
    }
  }

  // Load data initially
  loadData();
</script>

<main class="container">
  <h1>Popugai Agent</h1>

  {#if errorMsg}
    <div class="error">{errorMsg}</div>
  {/if}

  <div class="tabs">
    <button class:active={activeTab === 'keys'} on:click={() => activeTab = 'keys'}>Keys</button>
    <button class:active={activeTab === 'hosts'} on:click={() => activeTab = 'hosts'}>Connections</button>
  </div>

  {#if activeTab === 'keys'}
    <div class="tab-content">
      <h2>Add Key</h2>
      <div class="form-group">
        <input type="text" placeholder="Path to private key (e.g., /home/user/.ssh/id_rsa)" bind:value={newKeyPath} />
        <input type="text" placeholder="Name to save as (e.g., my_new_key)" bind:value={newKeyName} />
        <button on:click={handleAddKey}>Add</button>
      </div>

      <h2>Existing Keys</h2>
      {#if keys.length === 0}
        <p>No keys found.</p>
      {:else}
        <ul>
          {#each keys as key}
            <li>
              <span>{key.Name}</span>
              <button class="delete-btn" on:click={() => handleDeleteKey(key.Name)}>Delete</button>
            </li>
          {/each}
        </ul>
      {/if}
    </div>
  {:else if activeTab === 'hosts'}
    <div class="tab-content">
      <h2>Assign Key to Host</h2>
      <div class="form-group">
        <input type="text" placeholder="Host Pattern (e.g., github.com)" bind:value={newHostPattern} />
        <input type="text" placeholder="IdentityFile Path (e.g., ~/.ssh/my_key)" bind:value={newHostKeyPath} />
        <button on:click={handleAssignKey}>Assign</button>
      </div>

      <h2>Configured Hosts</h2>
      {#if hosts.length === 0}
        <p>No hosts configured.</p>
      {:else}
        <ul>
          {#each hosts as host}
            <li>
              <span>{host.Host}</span>
              <span class="muted">({host.IdentityFile || 'Default'})</span>
            </li>
          {/each}
        </ul>
      {/if}
    </div>
  {/if}
</main>

<style>
  .container {
    max-width: 800px;
    margin: 0 auto;
    padding: 2rem;
    font-family: sans-serif;
  }
  h1 {
    text-align: center;
    color: #fff;
  }
  h2 {
    color: #ddd;
    margin-top: 2rem;
  }
  .error {
    background-color: #ffcccc;
    color: #cc0000;
    padding: 1rem;
    border-radius: 4px;
    margin-bottom: 1rem;
  }
  .tabs {
    display: flex;
    gap: 1rem;
    margin-bottom: 2rem;
    border-bottom: 1px solid #444;
    padding-bottom: 1rem;
  }
  .tabs button {
    background: none;
    border: none;
    color: #aaa;
    font-size: 1.2rem;
    cursor: pointer;
    padding: 0.5rem 1rem;
  }
  .tabs button.active {
    color: #fff;
    border-bottom: 2px solid #fff;
  }
  .form-group {
    display: flex;
    gap: 1rem;
    margin-bottom: 1rem;
  }
  input {
    flex: 1;
    padding: 0.5rem;
    border: 1px solid #444;
    border-radius: 4px;
    background: #222;
    color: #fff;
  }
  button {
    padding: 0.5rem 1rem;
    background-color: #007bff;
    color: white;
    border: none;
    border-radius: 4px;
    cursor: pointer;
  }
  button:hover {
    background-color: #0056b3;
  }
  .delete-btn {
    background-color: #dc3545;
  }
  .delete-btn:hover {
    background-color: #c82333;
  }
  ul {
    list-style: none;
    padding: 0;
  }
  li {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 1rem;
    background: #222;
    margin-bottom: 0.5rem;
    border-radius: 4px;
  }
  .muted {
    color: #888;
  }
</style>
