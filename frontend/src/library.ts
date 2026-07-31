/*
    I hate using React and others because of bloat and slow performance.
    This is a custom framework's basic. It is here for testing purposes.
    Shouldn't be used or build upon.
*/
interface Component {
    tag: string;
    template: string;
}

export const appendElement = (parent: string, child: Component) => {
    let parentElement = document.querySelector(parent);

    let { tag, template } = child;
    let element = document.createElement(tag);

    element.innerHTML = template;

    parentElement?.appendChild(element);
};

const createElement = (tag: string, template: (children: any) => string) => (children?: any) => ({
    tag: tag,
    template: template(children)
}) satisfies Component;

export const project_entry = createElement("p", 
    (children) => `Projects Directory: ${children}`
);