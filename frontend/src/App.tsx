import {useEffect, useState} from 'react';
import './App.css';
import {
    GetDeployments,
    GetNamespaces,
    GetPods
} from "../wailsjs/go/main/App";

function App() {
  const [namespaces, setNamespaces] = useState<string[]>([]);
  const [selectedNamespace, setSelectedNamespace] = useState("default");
  const [resource, setResource] = useState("pods");
  const [data, setData] = useState<any[]>([]);

  useEffect(() => {
    loadNamespaces();
  }, []);

  useEffect(() => {
    loadResources();
  }, [selectedNamespace, resource]);

  const loadNamespaces = async () => {
    const ns = await GetNamespaces();
    setNamespaces(ns);
  };

  const loadResources = async () => {
    if (resource === "pods") {
      const pods = await GetPods(selectedNamespace);
      setData(pods);
    }

    if (resource === "deployments") {
      const deployments = await GetDeployments(selectedNamespace);
      setData(deployments);
    }
  };

  return (
    <div className="container">
      <div className="sidebar">

        <div className="namespace-selector">
          <select
            value={selectedNamespace}
            onChange={(e) => setSelectedNamespace(e.target.value)}
          >
            {namespaces.map((ns) => (
              <option key={ns}>{ns}</option>
            ))}
          </select>
        </div>

        <div className="menu">
          <button onClick={() => setResource("pods")}>
            Pods
          </button>

          <button onClick={() => setResource("deployments")}>
            Deployments
          </button>

          <button onClick={() => setResource("services")}>
            Services
          </button>

          <button onClick={() => setResource("configmaps")}>
            ConfigMaps
          </button>
        </div>
      </div>

      <div className="content">
        <h2>
          {resource.toUpperCase()} - {selectedNamespace}
        </h2>

        <table>
          <thead>
            <tr>
              <th>Name</th>
              <th>Created</th>
            </tr>
          </thead>

          <tbody>
            {(data || []).map((item: any) => (
              <tr key={item.metadata.uid}>
                <td>{item.metadata.name}</td>
                <td>{item.metadata.creationTimestamp}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}

export default App
