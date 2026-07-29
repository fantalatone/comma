import './style.css';
import './app.css';

import { IsSetupDone, SelectDirectory, RetrieveProjects } from '../wailsjs/go/main/App';

const app = document.querySelector("#app");

while (await !IsSetupDone()) {
  await SelectDirectory();
}

let directories = await RetrieveProjects();

directories.forEach(project_dir => {
  let list_element = document.createElement("p");

  list_element.innerHTML = project_dir;
  app?.appendChild(list_element);
});

declare global {
    interface Window {
        greet: () => void;
    }
}
