import './style.css';
import './app.css';

import { IsConfigValid, GetProjectsDirectory, GetEnginesDirectory, RetrieveProjects, OpenProject } from '../wailsjs/go/main/App';

const root: Element = document.querySelector("#root")!;

const alterElement = (query: string, template: string) => document.querySelector(query)!.innerHTML = template;
const projectEntryElement = (project_name: string, callback: any) => {
    let new_node = document.createElement("p");
    new_node.appendChild(document.createTextNode(`Project Name: ${project_name}`));
    let open_project_button = document.createElement("button");
    open_project_button.innerText = "Open";
    open_project_button.addEventListener("click", _ => OpenProject(project_name));
    new_node.appendChild(open_project_button);
    return new_node;
}

if (await IsConfigValid()) {
    root.innerHTML = "Your config file is broken!"
}

const projects_directory : string = await GetProjectsDirectory();
const engines_directory : string = await GetEnginesDirectory();

alterElement("#projects_directory", `Projects Directory: ${projects_directory}`);
alterElement("#engines_directory", `Engines Directory: ${engines_directory}`);

let projects = await RetrieveProjects();
projects.forEach(project => {
    root.appendChild(projectEntryElement(project, () => {
        console.log("Hi")
    }));
});