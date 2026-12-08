import React from 'react';
import Translate from '@docusaurus/Translate';

export default function DevelopmentNotice({className, ...props}) {
  return (
    <div {...props} className={`${className || ''} docs-development-notice`}>
      <Translate
        id="site.developmentNotice"
        values={{
          command: <code>geko version</code>,
          baseline: <a href="https://github.com/YunusEmreAlps/geko/tree/v0.2.0/docs"><Translate id="site.baselineDocumentation">v0.2.0 documentation baseline</Translate></a>,
        }}>
        {'Development documentation — features may differ from released binaries. Check {command}. {baseline}.'}
      </Translate>
    </div>
  );
}
